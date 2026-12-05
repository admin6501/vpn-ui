package service

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mhsanaei/3x-ui/v2/config"
	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"github.com/mhsanaei/3x-ui/v2/xray"
)

func TestTelegramReportsFollowAccountStateAndOwnership(t *testing.T) {
	t.Setenv("VPNUI_DB_FOLDER", t.TempDir())
	if err := database.InitDB(config.GetDBPath()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.CloseDB() })
	db := database.GetDB()
	now := time.Now().UnixMilli()
	for _, record := range []any{
		&model.Account{Email: "Parked", Enable: true, TgID: 981, ExpiryTime: now + 1000},
		&model.Account{Email: "First", Enable: true, TgID: 981, SubID: "shared", TotalGB: 300},
		&model.Account{Email: "Other", Enable: true, TgID: 982, SubID: "shared"},
		&xray.ClientTraffic{Email: "first", Up: 40, Down: 20, Total: 60, ExpiryTime: -86400000},
		&xray.ClientTraffic{Email: "orphan", Enable: true},
		&model.Inbound{Tag: "report-one", Settings: `{"clients":[{"email":"FIRST","subId":"shared","tgId":982},{"email":"other","subId":"shared","tgId":982},{"email":"legacy","tgId":981,"enable":true}]}`},
		&model.Inbound{Tag: "report-two", Settings: `{"clients":[{"email":"First","subId":"shared","tgId":981},{"email":"Legacy","tgId":982,"enable":true}]}`},
	} {
		if err := db.Create(record).Error; err != nil {
			t.Fatal(err)
		}
	}
	bot := &Tgbot{}
	accounts, err := bot.telegramReportAccounts()
	if err != nil || len(accounts) != 4 {
		t.Fatalf("report returned %+v, %v", accounts, err)
	}
	usage, err := bot.telegramAccountTraffic("FIRST")
	// GORM may apply the traffic table's default enabled value on insert.
	if err != nil || usage == nil || usage.Total != 60 || usage.Up+usage.Down != 60 || usage.ExpiryTime != -86400000 {
		t.Fatalf("usage disagrees with the traffic counter: %+v, %v", usage, err)
	}
	if err := db.Model(&xray.ClientTraffic{}).Where("email = ?", "first").Update("enable", false).Error; err != nil {
		t.Fatal(err)
	}
	accounts, err = bot.telegramReportAccounts()
	if err != nil {
		t.Fatal(err)
	}
	reports := (telegramWarningThreshold{now: now, expiry: 2000}).recipients(accounts)
	if report := reports[981]; report.disabled != 1 || len(report.expiring) != 1 || report.expiring[0].Email != "Parked" {
		t.Fatalf("unexpected warning: %+v", report)
	}
	if bot.canAccessTelegramClient(982, "First") || bot.canAccessTelegramClient(981, "Legacy") || bot.telegramSubscriptionOwnedBy("First", 981) {
		t.Fatal("Telegram exposed an account or a shared subscription to the wrong identity")
	}
	if err := db.Model(&model.Account{}).Where("email = ?", "Other").Update("tg_id", 981).Error; err != nil {
		t.Fatal(err)
	}
	if !bot.telegramSubscriptionOwnedBy("First", 981) {
		t.Fatal("Telegram blocked a shared subscription owned by one identity")
	}
	if _, err := bot.assignTelegramAccountUser("parked", 983); err != nil {
		t.Fatal(err)
	}
	if !bot.canAccessTelegramClient(983, "Parked") || bot.canAccessTelegramClient(981, "Parked") {
		t.Fatal("Telegram assignment for a parked account did not follow the new owner")
	}
	if _, err := bot.editTelegramAccount("First", func(account *model.Account) error {
		account.TotalGB = 500
		return nil
	}, nil); err != nil {
		t.Fatal(err)
	}
	usage, err = bot.telegramAccountTraffic("First")
	if err != nil || usage == nil || usage.Total != 500 || usage.ExpiryTime != -86400000 {
		t.Fatalf("editing the traffic quota changed the expiry: %+v, %v", usage, err)
	}
}

func TestTelegramNumericCallbackPreservesLegacyAccountNames(t *testing.T) {
	action := "reset_exp_in"
	email := "imported account 23"
	want := []string{action, email, "0"}
	if got := telegramNumericCallback(action+" "+email+"\t0", 2); !slices.Equal(got, want) {
		t.Fatalf("decoded %+v, want %+v", got, want)
	}
}

func TestTelegramBackupScheduleAndMessageTime(t *testing.T) {
	t.Setenv("VPNUI_DB_FOLDER", t.TempDir())
	if err := database.InitDB(config.GetDBPath()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.CloseDB() })
	bot := &Tgbot{}
	if err := bot.settingService.setString("timeLocation", "Asia/Tehran"); err != nil {
		t.Fatal(err)
	}
	location, err := bot.settingService.GetTimeLocation()
	if err != nil {
		t.Fatal(err)
	}
	instant := time.Date(2026, 12, 4, 5, 0, 0, 0, time.UTC)
	if got := bot.formatMessageTime(instant); got != "2026-12-04 08:30:00 +03:30" {
		t.Fatalf("formatted message time = %q", got)
	}
	for spec, want := range map[string]time.Time{
		"30 8 * * *":   instant.Add(24 * time.Hour),
		"0 30 8 * * *": instant.Add(24 * time.Hour),
		"@daily":       time.Date(2026, 12, 5, 0, 0, 0, 0, location),
		"0 */6 * * *":  time.Date(2026, 12, 4, 12, 0, 0, 0, location),
	} {
		schedule, err := ParseTelegramSchedule(spec)
		if err != nil {
			t.Fatal(err)
		}
		if next := schedule.Next(instant.In(location)); !next.Equal(want) {
			t.Errorf("%s next run = %v, want %v", spec, next, want)
		}
	}
	if _, err := ParseTelegramSchedule("70 8 * * *"); err == nil {
		t.Fatal("invalid minute accepted")
	}
}

func TestTelegramClientDetailsShowOnlyTheAccountsPendingReservation(t *testing.T) {
	accounts := newAccountsDB(t)
	mk := func(email string) *model.Account {
		t.Helper()
		account, err := accounts.SaveAccountWithoutInbound(map[string]any{
			"email": email, "enable": true, "totalGB": float64(10 * gb),
			"renewalDuration": float64(30 * telegramDay),
		})
		if err != nil {
			t.Fatal(err)
		}
		return account
	}
	withPlan, withoutPlan := mk("reserved"), mk("auto-only")
	quota, duration, limit := int64(20*gb), int64(30*telegramDay), 2
	if err := accounts.ConfigureAutoRenewPlan(withPlan.Email, true, &limit, &AutoRenewPlan{Quota: &quota, Duration: &duration}); err != nil {
		t.Fatal(err)
	}
	if err := accounts.SetAutoRenew(withoutPlan.Email, true); err != nil {
		t.Fatal(err)
	}
	bot := &Tgbot{}
	details := bot.telegramClientRenewalDetails(withPlan.Email)
	if !strings.Contains(details, "20.00GB") || !strings.Contains(details, bot.I18nBot("tgbot.reservationSaved")) {
		t.Fatalf("missing actual reservation: %s", details)
	}
	other := bot.telegramClientRenewalDetails(withoutPlan.Email)
	if !strings.Contains(other, bot.I18nBot("tgbot.renewalEnabled")) || !strings.Contains(other, bot.I18nBot("tgbot.backupNoReservation")) {
		t.Fatalf("auto-renew without a plan was treated as a reservation: %s", other)
	}
	text := bot.clientInfoMsg(&xray.ClientTraffic{Email: withPlan.Email, Total: 10 * gb}, false, false, false, false, true, true)
	if index := strings.Index(text, details); index <= 0 || strings.TrimSpace(text[index+len(details):]) == "" {
		t.Fatalf("renewal and reservation must appear between traffic and its timestamp: %s", text)
	}
}

func TestTelegramTimestampFollowsPanelTimeZoneChanges(t *testing.T) {
	newAccountsDB(t)
	bot := &Tgbot{}
	instant := time.Date(2026, 12, 4, 23, 45, 0, 0, time.UTC)
	for _, test := range []struct{ zone, want string }{
		{"Asia/Tehran", "2026-12-05 03:15:00 +03:30"},
		{"Pacific/Chatham", "2026-12-05 13:30:00 +13:45"},
		{"America/New_York", "2026-12-04 18:45:00 -05:00"},
		{"UTC", "2026-12-04 23:45:00 +00:00"},
	} {
		if err := bot.settingService.setString("timeLocation", test.zone); err != nil {
			t.Fatal(err)
		}
		if got := bot.formatMessageTime(instant); got != test.want {
			t.Errorf("%s: formatted time = %q, want %q", test.zone, got, test.want)
		}
	}
}
