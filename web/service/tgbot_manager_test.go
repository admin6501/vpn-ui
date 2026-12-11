package service

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"
	"time"

	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
)

func TestTelegramManagerLinkAndBrandAreOwnerScoped(t *testing.T) {
	newAccountsDB(t)
	db := database.GetDB()
	first := model.User{Username: "manager-first", Enable: true, Permissions: model.PermEditClient}
	second := model.User{Username: "manager-second", Enable: true, Permissions: model.PermEditClient}
	for _, manager := range []*model.User{&first, &second} {
		if err := db.Create(manager).Error; err != nil {
			t.Fatal(err)
		}
		if err := SaveTelegramManagerFeatures(db, &model.User{Enable: true, IsPanelOwner: true}, manager.Id,
			TelegramFeatureLink|TelegramFeatureBrand|TelegramFeatureSupport|TelegramFeatureIntroduction); err != nil {
			t.Fatal(err)
		}
	}
	service := &Tgbot{}
	if err := service.SaveTelegramManagerBrand(&first, TelegramManagerBrand{Name: "First <VPN>", Support: "@first_help"}); err != nil {
		t.Fatal(err)
	}
	if err := service.SaveTelegramManagerBrand(&second, TelegramManagerBrand{Name: "Second", Support: "@second_help"}); err != nil {
		t.Fatal(err)
	}
	issue := func(manager model.User, marker byte, when time.Time) string {
		t.Helper()
		var value [32]byte
		value[0] = marker
		hash := sha256.Sum256(value[:])
		if err := db.Model(&model.TelegramManager{}).Where("user_id=?", manager.Id).
			UpdateColumns(map[string]any{"link_hash": hex.EncodeToString(hash[:]), "link_expires": when.UnixMilli()}).Error; err != nil {
			t.Fatal(err)
		}
		return telegramManagerPrefix + base64.RawURLEncoding.EncodeToString(value[:])
	}
	chatID := int64(20002)
	expiry := time.Now().Add(time.Hour)
	token := issue(first, 1, expiry)
	if err := consumeTelegramManagerLink(db, token, chatID); err != nil {
		t.Fatal(err)
	}
	if err := consumeTelegramManagerLink(db, token, chatID+1); err == nil {
		t.Fatal("consumed token was accepted")
	}
	if err := consumeTelegramManagerLink(db, issue(second, 2, expiry), chatID); err == nil {
		t.Fatal("Telegram account gained access to another manager")
	}
	if err := consumeTelegramManagerLink(db, issue(second, 3, time.Now().Add(-time.Hour)), chatID+1); err == nil {
		t.Fatal("expired token was accepted")
	}
	actor, err := telegramManagerActor(db, chatID)
	if err != nil || actor.Id != first.Id {
		t.Fatalf("incorrect management scope: %+v, %v", actor, err)
	}

	for _, user := range []model.User{first, second} {
		account := model.Account{Email: user.Username + "-client", OwnerAdminID: user.Id, OwnerConfirmed: true, TgID: chatID, TelegramConnectedAt: time.Now().UnixMilli()}
		if err := db.Create(&account).Error; err != nil {
			t.Fatal(err)
		}
		if err := db.Table("accounts").Where("id=?", account.Id).UpdateColumn("telegram_connected_at", time.Now().UnixMilli()).Error; err != nil {
			t.Fatal(err)
		}

		brand := service.telegramBrandForAccount(db, account.Id)
		if !brand.complete() || (user.Id == first.Id && !strings.Contains(brand.footer("Support"), "First &lt;VPN&gt;")) ||
			(user.Id == second.Id && brand.Support != "@second_help") {
			t.Fatalf("incorrect branding for account %d: %+v", account.Id, brand)
		}
	}
	if brand := service.telegramBrandForChat(chatID); brand != (TelegramManagerBrand{}) {
		t.Fatalf("generic message picked a brand for a multi-owner Telegram account: %+v", brand)
	}
	if err := service.DisconnectTelegramManager(&first); err != nil {
		t.Fatal(err)
	}
	if _, err := telegramManagerActor(db, chatID); err == nil {
		t.Fatal("revoked manager link still grants access")
	}
}

func TestTelegramManagerFeatureGrantsAreIndependentAndRevocable(t *testing.T) {
	newAccountsDB(t)
	db := database.GetDB()
	owner := &model.User{Enable: true, IsPanelOwner: true}
	admin := &model.User{Username: "telegram-admin", Enable: true, IsSuperAdmin: true}
	rep := &model.User{Username: "telegram-representative", Enable: true, IsReseller: true}
	for _, user := range []*model.User{admin, rep} {
		if err := db.Create(user).Error; err != nil {
			t.Fatal(err)
		}
		if features := TelegramManagerFeatures(db, user); features != 0 {
			t.Fatalf("new user %d has unexpected features: %d", user.Id, features)
		}
	}
	if err := SaveTelegramManagerFeatures(db, admin, admin.Id, TelegramFeatureGroup); err == nil {
		t.Fatal("administrator granted themself a bot feature")
	}
	if err := SaveTelegramManagerFeatures(db, owner, admin.Id, TelegramFeatureSingle|TelegramFeatureBrand); err != nil {
		t.Fatal(err)
	}
	if err := SaveTelegramManagerFeatures(db, owner, rep.Id, TelegramFeatureGroup); err != nil {
		t.Fatal(err)
	}
	if !campaignSendAllowed(db, admin, "id:1") || campaignSendAllowed(db, admin, "own") ||
		campaignSendAllowed(db, rep, "id:1") || !campaignSendAllowed(db, rep, "own") {
		t.Fatal("single and group message grants were not independent")
	}
	bot := &Tgbot{}
	if err := bot.SaveTelegramManagerBrand(admin, TelegramManagerBrand{Name: "Admin", Support: "@other"}); err == nil {
		t.Fatal("brand-only manager changed their support ID")
	}
	if err := bot.SaveTelegramManagerBrand(admin, TelegramManagerBrand{Name: "Admin"}); err != nil {
		t.Fatal(err)
	}
	if err := SaveTelegramManagerFeatures(db, owner, admin.Id, 0); err != nil {
		t.Fatal(err)
	}
	if campaignSendAllowed(db, admin, "id:1") || !campaignSendAllowed(db, rep, "own") ||
		!campaignSendAllowed(db, owner, "all") {
		t.Fatal("revocation affected the wrong account")
	}
}
