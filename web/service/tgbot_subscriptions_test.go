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
	if err := db.Table("accounts").Where("id=?", other.Id).UpdateColumns(map[string]any{
		"tg_id": account.TgID, "telegram_connected_at": now.UnixMilli(),
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&xray.ClientTraffic{}).Where("email=?", other.Email).Update("up", 7*gb).Error; err != nil {
		t.Fatal(err)
	}
	service.SendSubscriptionNotices()
	expect("هشدار وضعیت سرویس", "1.00GB", other.Email)
	service.SendSubscriptionNotices()
	if len(messages) != 0 {
		t.Fatal("each shared-recipient warning should have its own persisted delivery state")
	}

}
