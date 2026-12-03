package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"github.com/mhsanaei/3x-ui/v2/web/locale"
	"github.com/mhsanaei/3x-ui/v2/xray"
	"github.com/mymmrac/telego"
)

func TestTelegramSubscriptionNoticesTargetLinkedClientAndDoNotRepeat(t *testing.T) {
	newAccountsDB(t)
	db := database.GetDB()
	if err := locale.InitLocalizer(os.DirFS(".."), telegramTestLanguage("en-US")); err != nil {
		t.Fatal(err)
	}
	account := model.Account{Email: "demo-config", Enable: true, TgID: 67890}
	if err := db.Create(&account).Error; err != nil {
		t.Fatal(err)
	}
	const gb = 1 << 30
	if err := db.Create(&xray.ClientTraffic{Email: account.Email, Enable: true, Total: 2 * gb, Up: gb}).Error; err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	notice := model.TelegramRenewalNotice{AccountID: account.Id, TelegramID: account.TgID, Quota: 3 * gb, Expiry: now.Add(72 * time.Hour).UnixMilli()}
	if err := db.Create(&notice).Error; err != nil {
		t.Fatal(err)
	}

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

	service := &Tgbot{}
	service.SendSubscriptionNotices()
	service.SendSubscriptionNotices()
	if len(messages) != 2 {
		t.Fatalf("want two notifications without a repeat, got %d", len(messages))
	}
	renewed, low := <-messages, <-messages
	for _, msg := range []struct {
		ChatID int64  `json:"chat_id"`
		Text   string `json:"text"`
	}{renewed, low} {
		if msg.ChatID != account.TgID || !strings.Contains(msg.Text, account.Email) {
			t.Fatalf("notice did not include the linked client: %+v", msg)
		}
	}
	if !strings.Contains(renewed.Text, "renewed automatically") || !strings.Contains(renewed.Text, "3.00GB") ||
		!strings.Contains(low.Text, "1.00GB") {
		t.Fatalf("incorrect notice content: %q, %q", renewed.Text, low.Text)
	}
}
