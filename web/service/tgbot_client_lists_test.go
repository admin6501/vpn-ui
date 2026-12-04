package service

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/xray"
	"github.com/mymmrac/telego"
)

func TestTelegramClientListsFillVerticalColumns(t *testing.T) {
	bot := &Tgbot{}
	var clients []telegramListedClient
	for i := 1; i <= 76; i++ {
		clients = append(clients, telegramListedClient{email: fmt.Sprintf("client-%02d", i)})
	}
	rows, page, pages := bot.telegramClientButtons(clients, "sorted", 0)
	if page != 0 || pages != 2 || len(rows) != 26 || rows[25][0].CallbackData != "client_page sorted 1" {
		t.Fatalf("wrong first page: %d / %d (%d rows)", page, pages, len(rows))
	}
	for i, row := range rows[:25] {
		if len(row) != 3 {
			t.Fatalf("row %d does not have three columns", i+1)
		}
		for col, button := range row {
			want := clients[col*25+i].email
			if button.Text != want || button.CallbackData != "client_pick sorted 0 "+want {
				t.Fatalf("row %d column %d: %+v", i+1, col+1, button)
			}
		}
	}
	rows, page, pages = bot.telegramClientButtons(clients, "sorted", 1)
	if page != 1 || pages != 2 || len(rows) != 2 || len(rows[0]) != 1 ||
		rows[0][0].Text != "client-76" || rows[1][0].CallbackData != "client_page sorted 0" {
		t.Fatalf("wrong last page: %+v", rows)
	}
}

func TestTelegramNearEndListDeduplicatesAndExcludesInvalidClients(t *testing.T) {
	accounts := newAccountsDB(t)
	now := time.Now().Truncate(time.Millisecond)
	for _, fixture := range []struct {
		name      string
		enabled   bool
		remaining int64
		duration  time.Duration
	}{
		{"both", true, gb / 2, 12 * time.Hour},
		{"only-quota", true, gb / 4, 25 * time.Hour},
		{"only-time", true, 2 * gb, 23 * time.Hour},
		{"exact-thresholds", true, gb, 24 * time.Hour},
		{"already-expired", true, gb / 2, -time.Hour},
		{"disabled", false, gb / 2, time.Hour},
		{"spent", true, 0, time.Hour},
	} {
		account, err := accounts.SaveAccountWithoutInbound(map[string]any{
			"email": fixture.name, "enable": fixture.enabled, "totalGB": float64(3 * gb),
			"expiryTime": float64(now.Add(fixture.duration).UnixMilli()),
		})
		if err != nil {
			t.Fatal(err)
		}
		updates := map[string]any{"up": 3*gb - fixture.remaining, "enable": fixture.enabled}
		if err := database.GetDB().Model(&xray.ClientTraffic{}).Where("email=?", account.Email).Updates(updates).Error; err != nil {
			t.Fatal(err)
		}
	}
	bot := &Tgbot{}
	rows, err := bot.telegramNearEndClients(now)
	if err != nil || len(rows) != 3 || rows[0].email != "both" || rows[1].email != "only-quota" || rows[2].email != "only-time" ||
		!strings.Contains(rows[0].hint, "512") || !strings.Contains(rows[0].hint, "12h") {
		t.Fatalf("unexpected near-end list: %+v, %v", rows, err)
	}
	sorted, err := bot.telegramListClients("sorted", 0, true)
	if err != nil || len(sorted) != 7 || sorted[0].email != "spent" || sorted[len(sorted)-1].email != "only-time" {
		t.Fatalf("traffic order changed: %+v, %v", sorted, err)
	}
}

func TestTelegramClientListCallbacksShowCorrectDetailsAndReturn(t *testing.T) {
	accounts := newAccountsDB(t)
	account, err := accounts.SaveAccountWithoutInbound(map[string]any{
		"email": "Client With Space", "enable": true, "totalGB": float64(gb),
	})
	if err != nil {
		t.Fatal(err)
	}
	const userID = 81234
	if err := database.GetDB().Model(account).Update("tg_id", userID).Error; err != nil {
		t.Fatal(err)
	}
	edits := make(chan telego.EditMessageTextParams, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/editMessageText") {
			var edit telego.EditMessageTextParams
			if err := json.NewDecoder(r.Body).Decode(&edit); err != nil {
				t.Error(err)
			}
			edits <- edit
			_, _ = fmt.Fprint(w, `{"ok":true,"result":{"message_id":7,"date":1,"chat":{"id":81234,"type":"private"}}}`)
			return
		}
		_, _ = fmt.Fprint(w, `{"ok":true,"result":true}`)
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
	service := &Tgbot{}
	click := func(id int64, action string, admin bool) {
		chat := telego.Chat{ID: id, Type: telego.ChatTypePrivate}
		service.answerCallback(&telego.CallbackQuery{ID: "test", From: telego.User{ID: id},
			Message: &telego.Message{MessageID: 7, Chat: chat}, Data: action}, admin)
	}
	click(999, "client_pick usage 0 "+account.Email, false)
	click(userID, "client_page sorted 0", false)
	if len(edits) > 0 {
		t.Fatal("subscriber was able to open an unauthorized view")
	}
	click(userID, "client_pick usage 0 "+account.Email, false)
	if len(edits) != 1 {
		t.Fatal("client detail was not displayed")
	}
	detail := <-edits
	if detail.ReplyMarkup == nil || detail.ReplyMarkup.InlineKeyboard[0][0].CallbackData != "client_pick usage 0 "+account.Email ||
		!strings.Contains(detail.Text, service.I18nBot("tgbot.reservationStatus")) {
		t.Fatalf("wrong detail: %+v", detail)
	}
	back := detail.ReplyMarkup.InlineKeyboard[1][0].CallbackData
	if back != "client_page usage 0" {
		t.Fatalf("wrong back destination: %q", back)
	}
	click(userID, back, false)
	if len(edits) != 1 || (<-edits).ReplyMarkup.InlineKeyboard[0][0].Text != account.Email {
		t.Fatal("back did not restore the authorized list")
	}
	click(999, "client_pick sorted 1 "+account.Email, true)
	if len(edits) != 1 {
		t.Fatal("admin detail was not displayed")
	}
	rows := (<-edits).ReplyMarkup.InlineKeyboard
	if rows[len(rows)-2][0].CallbackData != "client_page sorted 1" {
		t.Fatal("admin detail lost its originating page")
	}
	for _, admin := range []bool{false, true} {
		for _, row := range service.telegramMainKeyboard(admin).InlineKeyboard {
			for _, button := range row {
				switch button.CallbackData {
				case "reset_all_traffics", "commands", "client_commands", "get_banlogs":
					t.Fatalf("removed button remains in menu: %q", button.CallbackData)
				}
			}
		}
	}
}
