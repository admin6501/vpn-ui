package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"github.com/mhsanaei/3x-ui/v2/xray"
	"github.com/mymmrac/telego"
)

func TestTelegramSubscriptionNoticesTargetLinkedClientAndDoNotRepeat(t *testing.T) {
	accounts := newAccountsDB(t)
	db := database.GetDB()
	now := time.Now()
	const gb = 1 << 30
	account := renewFixture(t, accounts, 10*gb, now.Add(12*time.Hour).UnixMilli(), 30*telegramDay, true)
	setTelegramTestOwnerBrand(t, account.Id)
	account.TgID = 67890
	if err := db.Table("accounts").Where("id=?", account.Id).UpdateColumns(map[string]any{"tg_id": account.TgID, "telegram_connected_at": now.UnixMilli()}).Error; err != nil {
		t.Fatal(err)
	}
	setUsage := func(up, expiry int64) {
		t.Helper()
		if err := db.Model(&xray.ClientTraffic{}).Where("email=?", account.Email).
			Updates(map[string]any{"up": up, "down": 0, "expiry_time": expiry}).Error; err != nil {
			t.Fatal(err)
		}
	}
	setUsage(9*gb, now.Add(12*time.Hour).UnixMilli())

	messages := make(chan struct {
		ChatID int64  `json:"chat_id"`
		Text   string `json:"text"`
	}, 8)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var message struct {
			ChatID int64  `json:"chat_id"`
			Text   string `json:"text"`
		}
		if err := json.NewDecoder(r.Body).Decode(&message); err != nil {
			t.Error(err)
		}
		messages <- message
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"result":{"message_id":1,"date":1,"chat":{"id":67890,"type":"private"}}}`))
	}))
	defer server.Close()
	client, err := telego.NewBot("123456789:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", telego.WithAPIServer(server.URL), telego.WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatal(err)
	}
	tgBotMutex.Lock()
	previous, wasRunning := bot, isRunning
	bot, isRunning = client, true
	tgBotMutex.Unlock()
	defer func() {
		tgBotMutex.Lock()
		bot, isRunning = previous, wasRunning
		tgBotMutex.Unlock()
	}()

	expect := func(want ...string) {
		t.Helper()
		if len(messages) != 1 {
			t.Fatalf("want exactly one message, got %d", len(messages))
		}
		message := <-messages
		if message.ChatID != account.TgID {
			t.Fatalf("wrong recipient: %+v", message)
		}
		for _, part := range want {
			if !strings.Contains(message.Text, part) {
				t.Fatalf("missing %q in %q", part, message.Text)
			}
		}
		if len(want) > 0 && want[0] == "هشدار وضعیت سرویس" && strings.Contains(message.Text, "پشتیبانی:") && !strings.Contains(message.Text, "@vpnui_support") {
			t.Fatalf("blank support displayed: %q", message.Text)
		}
	}
	service := &Tgbot{}
	service.SendSubscriptionNotices()
	expect("هشدار وضعیت سرویس", "1.00GB", "اعتبار باقی‌مانده")
	(&Tgbot{}).SendSubscriptionNotices()
	if len(messages) != 0 {
		t.Fatal("duplicate warning after recreating service")
	}
	if err := (&SettingService{}).setString("tgSupportUsername", "@vpnui_support"); err != nil {
		t.Fatal(err)
	}
	quota, duration, limit := int64(20*gb), int64(30*telegramDay), 1
	plan := &AutoRenewPlan{Quota: &quota, Duration: &duration}
	for range 2 {
		if err := accounts.ConfigureAutoRenewPlan(account.Email, true, &limit, plan); err != nil {
			t.Fatal(err)
		}
	}
	service.SendSubscriptionNotices()
	expect("رزرو بسته", "وضعیت: رزرو شده", "20.00GB", "30 روز", "@vpnui_support")
	if err := accounts.RenewAccount(&model.User{IsSuperAdmin: true}, account.Email, nil); err != nil {
		t.Fatal(err)
	}
	service.SendSubscriptionNotices()
	expect("تمدید سرویس", "وضعیت: فعال", "10.00GB", "30 روز", "@vpnui_support")
	setUsage(10*gb, now.Add(72*time.Hour).UnixMilli())
	service.SendSubscriptionNotices()
	expect("هشدار وضعیت سرویس", "0.00B", "اعتبار باقی‌مانده", "@vpnui_support")
	setUsage(0, now.Add(36*time.Hour).UnixMilli())
	service.SendSubscriptionNotices()
	if len(messages) != 0 {
		t.Fatal("validity warning sent above the default threshold")
	}
	if err := (&SettingService{}).setString("tgExpiryWarningDays", "2"); err != nil {
		t.Fatal(err)
	}
	service.SendSubscriptionNotices()
	expect("هشدار وضعیت سرویس", "10.00GB", "1 روز", "@vpnui_support")
	if err := (&SettingService{}).setString("tgQuotaWarningGB", "2"); err != nil {
		t.Fatal(err)
	}
	setUsage(8*gb, now.Add(36*time.Hour).UnixMilli())
	service.SendSubscriptionNotices()
	expect("هشدار وضعیت سرویس", "2.00GB", "1 روز", "@vpnui_support")
	other, err := accounts.SaveAccountWithoutInbound(map[string]any{
		"email": "same-telegram-other-client", "enable": true, "totalGB": float64(8 * gb),
	})
	if err != nil {
		t.Fatal(err)
	}
	otherOwner := model.User{Username: "telegram-other-owner", Enable: true, Permissions: model.PermEditClient}
	if err := db.Create(&otherOwner).Error; err != nil {
		t.Fatal(err)
	}
	if err := SaveTelegramManagerFeatures(db, &model.User{Enable: true, IsPanelOwner: true}, otherOwner.Id,
		TelegramFeatureBrand|TelegramFeatureSupport); err != nil {
		t.Fatal(err)
	}
	if err := service.SaveTelegramManagerBrand(&otherOwner, TelegramManagerBrand{Name: "Other brand", Support: "@other_support"}); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("accounts").Where("id=?", other.Id).UpdateColumns(map[string]any{
		"tg_id": account.TgID, "telegram_connected_at": now.UnixMilli(),
		"owner_admin_id": otherOwner.Id, "owner_confirmed": true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&xray.ClientTraffic{}).Where("email=?", other.Email).Update("up", 7*gb).Error; err != nil {
		t.Fatal(err)
	}
	service.SendSubscriptionNotices()
	expect("هشدار وضعیت سرویس", "1.00GB", other.Email, "@other_support", "Other brand")
	service.SendSubscriptionNotices()
	if len(messages) != 0 {
		t.Fatal("each shared-recipient warning should have its own persisted delivery state")
	}

}

func TestTelegramAutoRenewCancellationQueuesOnceAndRetriesFailedSend(t *testing.T) {
	accounts := newAccountsDB(t)
	db := database.GetDB()
	account := renewFixture(t, accounts, 10*gb, time.Now().Add(72*time.Hour).UnixMilli(), 30*telegramDay, false)
	setTelegramTestOwnerBrand(t, account.Id)
	if err := db.Table("accounts").Where("id=?", account.Id).UpdateColumns(map[string]any{
		"tg_id": 67890, "telegram_connected_at": time.Now().Add(-time.Minute).UnixMilli(),
	}).Error; err != nil {
		t.Fatal(err)
	}
	for _, enabled := range []bool{true, true, false, false} {
		if err := accounts.SetAutoRenew(account.Email, enabled); err != nil {
			t.Fatal(err)
		}
	}
	var queued []model.TelegramRenewalNotice
	if err := db.Order("id").Find(&queued).Error; err != nil || len(queued) != 2 ||
		queued[0].Kind != model.TelegramAutoRenewEnabled || queued[1].Kind != model.TelegramAutoRenewCancelled {
		t.Fatalf("expected exactly two state changes in queue: %+v, %v", queued, err)
	}
	texts := make(chan string, 8)
	service := &Tgbot{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var message struct {
			ChatID int64  `json:"chat_id"`
			Text   string `json:"text"`
		}
		if err := json.NewDecoder(r.Body).Decode(&message); err != nil {
			t.Error(err)
		}
		if message.ChatID != 67890 {
			t.Errorf("unexpected Telegram recipient: %d", message.ChatID)
		}
		fail := len(texts) == 1
		texts <- message.Text
		w.Header().Set("Content-Type", "application/json")
		if fail {
			w.WriteHeader(400)
			_, _ = w.Write([]byte(`{"ok":false,"error_code":400,"description":"temporary test rejection"}`))
			return
		}
		_, _ = w.Write([]byte(`{"ok":true,"result":{"message_id":1,"date":1,"chat":{"id":67890,"type":"private"}}}`))
	}))
	defer server.Close()
	client, err := telego.NewBot("123456789:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", telego.WithAPIServer(server.URL), telego.WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatal(err)
	}
	tgBotMutex.Lock()
	oldBot, oldRunning := bot, isRunning
	bot, isRunning = client, true
	tgBotMutex.Unlock()
	defer func() {
		tgBotMutex.Lock()
		bot, isRunning = oldBot, oldRunning
		tgBotMutex.Unlock()
	}()
	service.SendSubscriptionNotices()
	pending := model.TelegramRenewalNotice{}
	if err := db.First(&pending, queued[1].ID).Error; err != nil || pending.AttemptAt == 0 {
		t.Fatalf("failed delivery was lost or marked successful: %+v %v", pending, err)
	}
	service.SendSubscriptionNotices()
	if len(texts) != 2 {
		t.Fatalf("retried without waiting for the retry window: %d calls", len(texts))
	}
	if err := db.Model(&pending).Update("attempt_at", 0).Error; err != nil {
		t.Fatal(err)
	}
	service.SendSubscriptionNotices()
	service.SendSubscriptionNotices()
	if len(texts) != 3 {
		t.Fatalf("incorrect success or duplicate delivery: %d calls", len(texts))
	}
	want := []string{"tgbot.autoRenewEnabledNotice", "tgbot.autoRenewCancelledNotice", "tgbot.autoRenewCancelledNotice"}
	for _, key := range want {
		if message := <-texts; !strings.Contains(message, service.I18nBot(key)) || !strings.Contains(message, account.Email) {
			t.Fatalf("bad event notification %s: %q", key, message)
		}
	}
}

func setTelegramTestOwnerBrand(t *testing.T, accountID int) {
	t.Helper()
	db := database.GetDB()
	var owner model.User
	if err := db.Where("is_panel_owner").Take(&owner).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&model.Account{}).Where("id=?", accountID).
		UpdateColumns(map[string]any{"owner_admin_id": owner.Id, "owner_confirmed": true}).Error; err != nil {
		t.Fatal(err)
	}
	for key, value := range map[string]string{"tgBrandName": "Panel Test", "tgSupportUsername": "@panel_test"} {
		if err := (&SettingService{}).setString(key, value); err != nil {
			t.Fatal(err)
		}
	}
}
