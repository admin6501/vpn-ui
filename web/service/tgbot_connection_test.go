package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mhsanaei/3x-ui/v2/config"
	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"github.com/mymmrac/telego"
)

func TestTelegramLinkRotationReplayAndIsolation(t *testing.T) {
	accounts := newAccountsDB(t)
	db := database.GetDB()
	first := renewFixture(t, accounts, 10*gb, time.Now().Add(48*time.Hour).UnixMilli(), 2*telegramDay, true)
	second := model.Account{Email: "another-telegram-client"}
	if err := db.Create(&second).Error; err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	issue := func(email string, at time.Time) string {
		t.Helper()
		payload, _, err := issueTelegramLink(db, email, at)
		if err != nil || len(payload) > 64 {
			t.Fatalf("issue: %q, %v", payload, err)
		}
		return payload
	}
	outdated := issue(first.Email, now)
	candidate := issue(first.Email, now.Add(time.Second))
	var stored model.Account
	if err := db.First(&stored, first.Id).Error; err != nil || stored.TelegramLinkHash == nil ||
		strings.Contains(candidate, *stored.TelegramLinkHash) || len(*stored.TelegramLinkHash) != 64 {
		t.Fatalf("expected a SHA-256 digest, not a raw key: %v", err)
	}
	if err := consumeTelegramLink(db, outdated, 346543, "", now); !errors.Is(err, errTelegramLinkInvalid) {
		t.Fatalf("rotated token accepted: %v", err)
	}
	if err := consumeTelegramLink(db, candidate, 346543, "", now.Add(25*time.Hour)); !errors.Is(err, errTelegramLinkInvalid) {
		t.Fatalf("expired token accepted: %v", err)
	}

	var group sync.WaitGroup
	results := make(chan error, 2)
	for _, id := range []int64{346543, 346544} {
		group.Go(func() { results <- consumeTelegramLink(db, candidate, id, "client_user", now) })
	}
	group.Wait()
	close(results)
	success := 0
	for err := range results {
		if err == nil {
			success++
		} else if !errors.Is(err, errTelegramLinkInvalid) {
			t.Fatal(err)
		}
	}
	conn, err := (&Tgbot{}).TelegramConnection(first.Email)
	if success != 1 || err != nil || conn.ConnectedAt != now.UnixMilli() || conn.Username != "client_user" || conn.LinkExpires != 0 || conn.Link != "" {
		t.Fatalf("unexpected stored connection: successes=%d, %+v, %v", success, conn, err)
	}
	if err := db.Exec("CREATE UNIQUE INDEX idx_accounts_verified_telegram_user ON accounts(tg_id) WHERE telegram_connected_at>0 AND tg_id>0").Error; err != nil {
		t.Fatal(err)
	}
	if err := database.CloseDB(); err != nil {
		t.Fatal(err)
	}
	if err := database.InitDB(config.GetDBPath()); err != nil {
		t.Fatal(err)
	}
	db = database.GetDB()
	for _, email := range []string{second.Email, "third-telegram-client", "fourth-telegram-client"} {
		if email != second.Email {
			if err := db.Create(&model.Account{Email: email}).Error; err != nil {
				t.Fatal(err)
			}
		}
		token := issue(email, now)
		if err := consumeTelegramLink(db, token, conn.UserID, "", now); err != nil {
			t.Fatalf("link %s using the same Telegram account: %v", email, err)
		}
	}
	found, err := (&Tgbot{}).telegramUserAccounts(conn.UserID)
	if err != nil || len(found) != 4 {
		t.Fatalf("want four subscriptions for one Telegram account: %d, %v", len(found), err)
	}
	if err := (&Tgbot{}).DisconnectTelegram(&model.User{Enable: true, IsSuperAdmin: true}, first.Email); err != nil {
		t.Fatal(err)
	}
	found, err = (&Tgbot{}).telegramUserAccounts(conn.UserID)
	if err != nil || len(found) != 3 {
		t.Fatalf("disconnect should leave three active links: %d, %v", len(found), err)
	}
	updated, err := accounts.GetAccountByEmail(first.Email)
	if err != nil || updated.TgID != 0 || updated.TelegramUsername != "" || updated.TotalGB != first.TotalGB || updated.ExpiryTime != first.ExpiryTime || updated.Enable != first.Enable || updated.SubID != first.SubID {
		t.Fatalf("disconnect affected unrelated fields: %+v, %v", updated, err)
	}
	tokenAgain := issue(first.Email, now)
	if err := consumeTelegramLink(db, tokenAgain, 346545, "", now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := issueTelegramLink(db, first.Email, now); err == nil {
		t.Fatal("issued a new link while connected")
	}
}

func TestTelegramBrandSettingsReadLive(t *testing.T) {
	newAccountsDB(t)
	bot := &Tgbot{}
	db := database.GetDB()
	var owner model.User
	if err := db.Where("is_panel_owner").Take(&owner).Error; err != nil {
		t.Fatal(err)
	}
	footer := func() string { return bot.telegramBrandForOwner(db, owner.Id).footer("Support") }
	if footer() != "" || bot.brandAdvertisement() != "" {
		t.Fatal("blank brand settings should remain invisible")
	}
	for key, value := range map[string]string{
		"tgBrandName":          "ALPHA <VPN>",
		"tgSupportUsername":    "@alpha_support",
		"tgBrandAdvertisement": "📢 معرفی\nhttps://example.com/",
	} {
		if err := (&SettingService{}).setString(key, value); err != nil {
			t.Fatal(err)
		}
	}
	if footer := footer(); !strings.Contains(footer, "ALPHA &lt;VPN&gt;") || !strings.Contains(footer, "@alpha_support") ||
		bot.brandAdvertisement() != "📢 معرفی\nhttps://example.com/" {
		t.Fatalf("settings were not loaded live: %q", footer)
	}
	for _, key := range []string{"tgBrandName", "tgSupportUsername", "tgBrandAdvertisement"} {
		if err := (&SettingService{}).setString(key, ""); err != nil {
			t.Fatal(err)
		}
	}
	if footer() != "" || bot.brandAdvertisement() != "" {
		t.Fatal("removing settings should take effect without restarting")
	}
}

func TestTelegramStartBindsOnlyAPISenderAndShowsAdvertisementButton(t *testing.T) {
	newAccountsDB(t)
	var owner model.User
	if err := database.GetDB().Where("is_panel_owner").Take(&owner).Error; err != nil {
		t.Fatal(err)
	}
	account := model.Account{Email: "telegram-start-client", OwnerAdminID: owner.Id, OwnerConfirmed: true}
	if err := database.GetDB().Create(&account).Error; err != nil {
		t.Fatal(err)
	}
	const ad = "📢 معرفی و خدمات\nhttps://example.com/"
	for key, value := range map[string]string{
		"tgBrandAdvertisement": ad,
		"tgBrandName":          "Test VPN",
		"tgSupportUsername":    "@test_support",
	} {
		if err := (&SettingService{}).setString(key, value); err != nil {
			t.Fatal(err)
		}
	}
	messages := make(chan telego.SendMessageParams, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/getMe") {
			_, _ = w.Write([]byte(`{"ok":true,"result":{"id":7264901,"is_bot":true,"first_name":"Demo","username":"alpha_vpn_test_bot"}}`))
			return
		}
		var payload struct {
			Text        string                       `json:"text"`
			ReplyMarkup *telego.InlineKeyboardMarkup `json:"reply_markup"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		messages <- telego.SendMessageParams{Text: payload.Text, ReplyMarkup: payload.ReplyMarkup}
		_, _ = w.Write([]byte(`{"ok":true,"result":{"message_id":1,"date":1,"chat":{"id":587222,"type":"private"}}}`))
	}))
	defer server.Close()
	client, err := telego.NewBot("123456789:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", telego.WithAPIServer(server.URL), telego.WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatal(err)
	}
	tgBotMutex.Lock()
	previous, previousContext, wasRunning := bot, botRunCtx, isRunning
	bot, botRunCtx, isRunning = client, context.Background(), true
	tgBotMutex.Unlock()
	defer func() {
		tgBotMutex.Lock()
		bot, botRunCtx, isRunning = previous, previousContext, wasRunning
		tgBotMutex.Unlock()
	}()
	service := &Tgbot{}
	if _, err := service.GenerateTelegramLink(context.Background(), &model.User{Enable: true}, account.Email); err == nil {
		t.Fatal("administrator without client access generated a link")
	}
	link, err := service.GenerateTelegramLink(context.Background(), &model.User{Enable: true, IsSuperAdmin: true}, account.Email)
	payload, ok := strings.CutPrefix(link.Link, "https://t.me/alpha_vpn_test_bot?start=")
	if err != nil || !ok {
		t.Fatalf("invalid bot deep link: %v", err)
	}
	sender := &telego.User{ID: 587222, FirstName: "Demo", Username: "example_user"}
	service.answerCommand(&telego.Message{
		Text: "/start " + payload, From: sender, Chat: telego.Chat{ID: sender.ID, Type: "private"},
	}, sender.ID, false)
	state, err := service.TelegramConnection(account.Email)
	if err != nil || state.UserID != sender.ID || state.Username != sender.Username {
		t.Fatalf("API sender not linked: %+v, %v", state, err)
	}
	select {
	case menu := <-messages:
		keyboard, ok := menu.ReplyMarkup.(*telego.InlineKeyboardMarkup)
		if !ok || keyboard == nil || strings.Contains(menu.Text, ad) {
			t.Fatalf("advertisement must be a menu choice: %+v", menu)
		}
		for _, row := range keyboard.InlineKeyboard {
			for _, button := range row {
				if button.CallbackData == telegramBrandAdvertisement {
					return
				}
			}
		}
		t.Fatal("advertisement button was missing")
	default:
		t.Fatal("bot sent no menu")
	}
}
