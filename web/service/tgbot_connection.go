package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"gorm.io/gorm"
)

const telegramLinkPrefix = "connect_"
const telegramLinkLifetime = 24 * time.Hour

var (
	errTelegramLinkInvalid    = errors.New("invalid or expired Telegram connection link")
	errTelegramIDInUse        = errors.New("Telegram account is already connected to another client")
	errTelegramBotUnavailable = errors.New("Telegram bot is unavailable")
)

type TelegramConnection struct {
	UserID      int64  `json:"userId,string"`
	Username    string `json:"username"`
	ConnectedAt int64  `json:"connectedAt"`
	LinkExpires int64  `json:"linkExpires"`
	Link        string `json:"link,omitempty"`
}

func (*Tgbot) TelegramConnection(email string) (TelegramConnection, error) {
	var account model.Account
	err := database.GetDB().Where("LOWER(TRIM(email))=?", accountKey(email)).
		Select("tg_id", "telegram_username", "telegram_connected_at", "telegram_link_expires").Take(&account).Error
	return TelegramConnection{
		UserID: account.TgID, Username: account.TelegramUsername,
		ConnectedAt: max(0, account.TelegramConnectedAt), LinkExpires: account.TelegramLinkExpires,
	}, err
}

func (t *Tgbot) GenerateTelegramLink(ctx context.Context, actor *model.User, email string) (TelegramConnection, error) {
	tgBotMutex.Lock()
	client, running := bot, isRunning
	tgBotMutex.Unlock()
	if client == nil || !running {
		return TelegramConnection{}, errTelegramBotUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	user, err := client.GetMe(ctx)
	if err != nil || user == nil || !telegramSupportUsernamePattern.MatchString(user.Username) {
		return TelegramConnection{}, errTelegramBotUnavailable
	}
	var payload string
	var expiry int64
	err = database.SnapshotTransaction(database.GetDB().WithContext(ctx), func(tx *gorm.DB) error {
		if _, err := telegramConnectionAccount(tx, actor, email); err != nil {
			return err
		}
		var err error
		payload, expiry, err = issueTelegramLink(tx, email, time.Now())
		return err
	})
	if err != nil {
		return TelegramConnection{}, err
	}
	return TelegramConnection{Link: "https://t.me/" + user.Username + "?start=" + payload, LinkExpires: expiry}, nil
}

func issueTelegramLink(db *gorm.DB, email string, now time.Time) (string, int64, error) {
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return "", 0, err
	}
	hash := sha256.Sum256(secret[:])
	expires := now.Add(telegramLinkLifetime).UnixMilli()
	result := db.Table("accounts").Where("LOWER(TRIM(email))=? AND telegram_connected_at<=0", accountKey(email)).
		UpdateColumns(map[string]any{"telegram_link_hash": hex.EncodeToString(hash[:]), "telegram_link_expires": expires})
	if result.Error != nil {
		return "", 0, result.Error
	}
	if result.RowsAffected != 1 {
		return "", 0, errors.New("disconnect the existing Telegram account before generating a link")
	}
	return telegramLinkPrefix + base64.RawURLEncoding.EncodeToString(secret[:]), expires, nil
}

var telegramUserNamePattern = regexp.MustCompile(`^[A-Za-z0-9_]{1,32}$`)

func consumeTelegramLink(db *gorm.DB, payload string, userID int64, username string, now time.Time) error {
	encoded, ok := strings.CutPrefix(payload, telegramLinkPrefix)
	secret, err := base64.RawURLEncoding.Strict().DecodeString(encoded)
	if !ok || err != nil || len(secret) != 32 || userID <= 0 {
		return errTelegramLinkInvalid
	}
	sum := sha256.Sum256(secret)
	hash := hex.EncodeToString(sum[:])
	if !telegramUserNamePattern.MatchString(username) {
		username = ""
	}
	return database.SnapshotTransaction(db, func(tx *gorm.DB) error {
		// The guarded write checks the token, its lifetime and both sides of the
		// binding in the same statement. Only the winning writer consumes it.
		result := tx.Table("accounts").Where("telegram_link_hash=? AND telegram_link_expires>? AND telegram_connected_at<=0", hash, now.UnixMilli()).
			Where("NOT EXISTS (SELECT 1 FROM accounts AS other WHERE other.tg_id=? AND other.id<>accounts.id)", userID).
			UpdateColumns(map[string]any{
				"tg_id": userID, "telegram_username": username, "telegram_connected_at": now.UnixMilli(),
				"telegram_link_hash": nil, "telegram_link_expires": 0,
				"telegram_low_quota_sent_to": 0, "telegram_low_time_sent_to": 0, "telegram_low_quota_attempt_at": 0,
			})
		if result.Error != nil || result.RowsAffected == 1 {
			return result.Error
		}
		var available int64
		if err := tx.Table("accounts").Where("telegram_link_hash=? AND telegram_link_expires>? AND telegram_connected_at<=0", hash, now.UnixMilli()).Count(&available).Error; err != nil {
			return err
		}
		if available != 0 {
			return errTelegramIDInUse
		}
		return errTelegramLinkInvalid
	})
}

func telegramConnectionAccount(tx *gorm.DB, actor *model.User, email string) (*model.Account, error) {
	if actor == nil || !actor.Enable {
		return nil, gorm.ErrRecordNotFound
	}
	account, err := (&AccountService{}).GetAccountByEmailTx(tx, email)
	if err != nil {
		return nil, err
	}
	if account == nil {
		return nil, gorm.ErrRecordNotFound
	}
	return account, checkAccountStatusAccess(tx, actor, account, false)
}

func (*Tgbot) DisconnectTelegram(actor *model.User, email string) error {
	return database.SnapshotTransaction(database.GetDB(), func(tx *gorm.DB) error {
		account, err := telegramConnectionAccount(tx, actor, email)
		if err != nil {
			return err
		}
		err = tx.Table("accounts").Where("id=?", account.Id).
			UpdateColumns(map[string]any{
				"tg_id": 0, "telegram_username": "", "telegram_connected_at": -1,
				"telegram_link_hash": nil, "telegram_link_expires": 0,
				"telegram_low_quota_sent_to": 0, "telegram_low_time_sent_to": 0, "telegram_low_quota_attempt_at": 0,
			}).Error
		if err != nil {
			return err
		}
		return tx.Where("account_id=?", account.Id).Delete(&model.TelegramRenewalNotice{}).Error
	})
}
