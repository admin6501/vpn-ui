package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	tu "github.com/mymmrac/telego/telegoutil"
	"gorm.io/gorm"
)

const telegramManagerPrefix = "manager_"

type TelegramManagerBrand struct {
	Name          string `json:"name"`
	Support       string `json:"support"`
	Advertisement string `json:"advertisement"`
}

func (b TelegramManagerBrand) complete() bool {
	return b.Name != "" && b.Support != ""
}

func (b TelegramManagerBrand) footer(contactLabel string) string {
	var parts []string
	if b.Support != "" {
		parts = append(parts, "👤 "+contactLabel+" "+html.EscapeString(b.Support))
	}
	if b.Name != "" {
		parts = append(parts, "— "+html.EscapeString(b.Name))
	}
	if len(parts) == 0 {
		return ""
	}
	return "\n\n" + strings.Join(parts, "\n\n")
}

func (t *Tgbot) SaveTelegramManagerBrand(actor *model.User, brand TelegramManagerBrand) error {
	if actor == nil || !actor.Enable || actor.IsPanelOwner || !actor.Can(model.PermEditClient) {
		return gorm.ErrRecordNotFound
	}
	brand.Name = strings.TrimSpace(brand.Name)
	brand.Support = strings.TrimPrefix(strings.TrimSpace(brand.Support), "@")
	brand.Advertisement = strings.TrimSpace(brand.Advertisement)
	if !utf8.ValidString(brand.Name) || !utf8.ValidString(brand.Advertisement) ||
		utf8.RuneCountInString(brand.Name) > 80 || strings.IndexFunc(brand.Name, unicode.IsControl) >= 0 ||
		utf8.RuneCountInString(brand.Advertisement) > 1500 ||
		(brand.Support != "" && !telegramSupportUsernamePattern.MatchString(brand.Support)) {
		return errors.New("invalid Telegram brand name, support username or advertisement")
	}
	if brand.Support != "" {
		brand.Support = "@" + brand.Support
	}
	return database.SnapshotTransaction(database.GetDB(), func(tx *gorm.DB) error {
		var m model.TelegramManager
		if err := tx.FirstOrCreate(&m, model.TelegramManager{UserID: actor.Id}).Error; err != nil {
			return err
		}
		return tx.Model(&m).UpdateColumns(map[string]any{
			"brand_name": brand.Name, "support": brand.Support, "advertisement": brand.Advertisement,
		}).Error
	})
}

// SaveTelegramBrandDefault controls menus only. Outbound messages always
// require the direct owner's own configured identity.
func (t *Tgbot) SaveTelegramBrandDefault(actor *model.User, enabled bool) error {
	if actor == nil || !actor.Enable || !actor.IsPanelOwner {
		return gorm.ErrRecordNotFound
	}
	return database.SnapshotTransaction(database.GetDB(), func(tx *gorm.DB) error {
		var p model.TelegramManager
		if err := tx.FirstOrCreate(&p, model.TelegramManager{UserID: actor.Id}).Error; err != nil {
			return err
		}
		return tx.Model(&p).UpdateColumn("use_default_for_unbranded", enabled).Error
	})
}

func (t *Tgbot) TelegramManagerProfile(actor *model.User) (model.TelegramManager, error) {
	var profile model.TelegramManager
	if actor == nil || !actor.Enable {
		return profile, gorm.ErrRecordNotFound
	}
	err := database.GetDB().Where("user_id=?", actor.Id).Take(&profile).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = nil
	}
	return profile, err
}

func (t *Tgbot) GenerateTelegramManagerLink(ctx context.Context, actor *model.User) (TelegramConnection, error) {
	if actor == nil || !actor.Enable {
		return TelegramConnection{}, gorm.ErrRecordNotFound
	}
	tgBotMutex.Lock()
	client, running := bot, isRunning
	tgBotMutex.Unlock()
	if client == nil || !running {
		return TelegramConnection{}, errTelegramBotUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	me, err := client.GetMe(ctx)
	if err != nil || me == nil || !telegramSupportUsernamePattern.MatchString(me.Username) {
		return TelegramConnection{}, errTelegramBotUnavailable
	}
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return TelegramConnection{}, err
	}
	hash := sha256.Sum256(secret[:])
	expires := time.Now().Add(10 * time.Minute).UnixMilli()
	err = database.SnapshotTransaction(database.GetDB().WithContext(ctx), func(tx *gorm.DB) error {
		var p model.TelegramManager
		if err := tx.FirstOrCreate(&p, model.TelegramManager{UserID: actor.Id}).Error; err != nil {
			return err
		}
		return tx.Model(&p).UpdateColumns(map[string]any{"link_hash": hex.EncodeToString(hash[:]), "link_expires": expires}).Error
	})
	if err != nil {
		return TelegramConnection{}, err
	}
	return TelegramConnection{Link: "https://t.me/" + me.Username + "?start=" + telegramManagerPrefix + base64.RawURLEncoding.EncodeToString(secret[:]), LinkExpires: expires}, nil
}

func consumeTelegramManagerLink(db *gorm.DB, payload string, telegramID int64) error {
	raw, ok := strings.CutPrefix(payload, telegramManagerPrefix)
	secret, err := base64.RawURLEncoding.Strict().DecodeString(raw)
	if !ok || err != nil || len(secret) != 32 || telegramID <= 0 {
		return errTelegramLinkInvalid
	}
	hash := sha256.Sum256(secret)
	result := db.Model(&model.TelegramManager{}).Where("link_hash=? AND link_expires>? AND user_id IN (SELECT id FROM users WHERE enable)", hex.EncodeToString(hash[:]), time.Now().UnixMilli()).
		UpdateColumns(map[string]any{"telegram_id": telegramID, "link_hash": nil, "link_expires": 0})
	if result.Error != nil || result.RowsAffected != 1 {
		return errTelegramLinkInvalid
	}
	return nil
}

func (t *Tgbot) DisconnectTelegramManager(actor *model.User) error {
	if actor == nil || !actor.Enable {
		return gorm.ErrRecordNotFound
	}
	return database.GetDB().Model(&model.TelegramManager{}).Where("user_id=?", actor.Id).
		UpdateColumns(map[string]any{"telegram_id": nil, "link_hash": nil, "link_expires": 0}).Error
}

func telegramManagerActor(db *gorm.DB, chatID int64) (*model.User, error) {
	var actor model.User
	err := db.Table("users").Select("users.*").Joins("JOIN telegram_managers m ON m.user_id=users.id").
		Where("m.telegram_id=? AND users.enable", chatID).Take(&actor).Error
	if err != nil {
		return nil, err
	}
	if actor.NeedsTwoFactorEnrollment() {
		return nil, gorm.ErrRecordNotFound
	}
	return &actor, nil
}

func (t *Tgbot) telegramBrandForOwner(db *gorm.DB, ownerID int) TelegramManagerBrand {
	var owner model.User
	if err := db.Select("id", "is_panel_owner", "enable").Take(&owner, ownerID).Error; err != nil || !owner.Enable {
		return TelegramManagerBrand{}
	}
	if owner.IsPanelOwner {
		name, _ := t.settingService.getString("tgBrandName")
		return TelegramManagerBrand{strings.TrimSpace(name), t.supportUsername(), t.brandAdvertisement()}
	}
	var ownerBrand model.TelegramManager
	if err := db.Where("user_id=?", ownerID).Take(&ownerBrand).Error; err != nil {
		return TelegramManagerBrand{}
	}
	return TelegramManagerBrand{ownerBrand.BrandName, ownerBrand.Support, ownerBrand.Advertisement}
}

func (t *Tgbot) telegramBrandForChat(chatID int64) TelegramManagerBrand {
	db := database.GetDB()
	if db == nil || chatID <= 0 {
		return TelegramManagerBrand{}
	}
	var owners []int
	err := db.Table("accounts AS a").
		Where("a.tg_id=? AND a.telegram_connected_at>0", chatID).
		Distinct("COALESCE("+database.VerifiedAccountOwnerSQL+",0)").Limit(2).Pluck("COALESCE("+database.VerifiedAccountOwnerSQL+",0)", &owners).Error
	if err != nil || len(owners) != 1 || owners[0] <= 0 {
		return TelegramManagerBrand{}
	}
	brand := t.telegramBrandForOwner(db, owners[0])
	if brand != (TelegramManagerBrand{}) {
		return brand
	}
	var policy model.TelegramManager
	if err := db.Table("telegram_managers").Select("telegram_managers.*").
		Joins("JOIN users ON users.id=telegram_managers.user_id").
		Where("users.is_panel_owner AND users.enable AND telegram_managers.use_default_for_unbranded").Take(&policy).Error; err == nil {
		return t.telegramBrandForOwner(db, policy.UserID)
	}
	return TelegramManagerBrand{}
}

func (t *Tgbot) telegramBrandForAccount(db *gorm.DB, accountID int) TelegramManagerBrand {
	var ownerID int
	err := db.Table("accounts AS a").Where("a.id=?", accountID).
		Select("COALESCE(" + database.VerifiedAccountOwnerSQL + ",0)").Scan(&ownerID).Error
	if err != nil || ownerID <= 0 {
		return TelegramManagerBrand{}
	}
	return t.telegramBrandForOwner(db, ownerID)
}

func (t *Tgbot) telegramBrandForLinkedClient(chatID int64, email string) TelegramManagerBrand {
	db := database.GetDB()
	if db == nil || chatID <= 0 {
		return TelegramManagerBrand{}
	}
	var ownerID int
	if err := db.Table("accounts AS a").
		Where("a.tg_id=? AND a.telegram_connected_at>0 AND LOWER(TRIM(a.email))=?", chatID, accountKey(email)).
		Select("COALESCE(" + database.VerifiedAccountOwnerSQL + ",0)").Scan(&ownerID).Error; err != nil || ownerID <= 0 {
		return TelegramManagerBrand{}
	}
	return t.telegramBrandForOwner(db, ownerID)
}

const telegramManagerMenu = "telegram_manager"
const telegramBrandEditPrompt = "برای تنظیم برند، دستور /brand را در خط اول، نام برند را در خط دوم، شناسهٔ پشتیبانی را در خط سوم و متن معرفی را از خط چهارم بنویسید."

func (t *Tgbot) telegramManagerCommand(chatID int64, input string) {
	actor, err := campaignActor(database.GetDB(), chatID)
	if err != nil {
		t.sendTelegramMessage(chatID, "حساب مدیریت را ابتدا از تنظیمات امنیت حساب در پنل به تلگرام متصل کنید.", t.withMainMenu(nil))
		return
	}
	if actor.IsPanelOwner {
		t.sendTelegramMessage(chatID, "برند اصلی از تنظیمات Telegram Bot پنل مدیریت می‌شود.", t.withMainMenu(nil))
		return
	}
	fields := strings.SplitN(strings.ReplaceAll(input, "\r\n", "\n"), "\n", 4)
	command, _, arguments := tu.ParseCommand(fields[0])
	if len(fields) < 3 || command != "brand" || len(arguments) != 0 {
		t.sendTelegramMessage(chatID, telegramBrandEditPrompt, t.withMainMenu(nil))
		return
	}
	brand := TelegramManagerBrand{Name: fields[1], Support: fields[2]}
	if len(fields) == 4 {
		brand.Advertisement = fields[3]
	}
	if err := t.SaveTelegramManagerBrand(actor, brand); err != nil {
		t.sendTelegramMessage(chatID, "ذخیرهٔ برند انجام نشد. نام حداکثر ۸۰ و متن معرفی حداکثر ۱۵۰۰ نویسه باشد. شناسهٔ پشتیبانی باید نام کاربری تلگرام باشد.", t.withMainMenu(nil))
		return
	}
	t.sendTelegramMessage(chatID, "تنظیمات برند ذخیره شد.", t.withMainMenu(nil))
}

func (t *Tgbot) showTelegramManager(chatID int64) {
	actor, err := telegramManagerActor(database.GetDB(), chatID)
	if err != nil {
		return
	}
	brand := t.telegramBrandForOwner(database.GetDB(), actor.Id)
	label := "مدیریت برند تلگرام"
	text := fmt.Sprintf("%s%s", label, brand.footer("پشتیبانی"))
	if !actor.IsPanelOwner {
		text += "\n\n" + telegramBrandEditPrompt
	}
	t.sendTelegramMessage(chatID, text, t.withMainMenu(tu.InlineKeyboard()))
}
