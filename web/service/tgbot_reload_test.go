package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/mhsanaei/3x-ui/v2/web/locale"
	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
)

type telegramTestLanguage string

func (lang telegramTestLanguage) GetTgLang() (string, error) { return string(lang), nil }

func TestTelegramAllLanguagesRespondAfterLanguageReload(t *testing.T) {
	newAccountsDB(t)
	messages := make(chan string, 8)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var data struct {
			Text string `json:"text"`
		}
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			t.Error(err)
		}
		messages <- data.Text
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"result":{"message_id":1,"date":1,"chat":{"id":1,"type":"private"}}}`))
	}))
	defer server.Close()
	client, err := telego.NewBot("123456789:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", telego.WithAPIServer(server.URL), telego.WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatal(err)
	}
	tgBotMutex.Lock()
	previous, wasRunning := bot, isRunning
	bot = client
	isRunning = true
	tgBotMutex.Unlock()
	defer func() { tgBotMutex.Lock(); bot = previous; isRunning = wasRunning; tgBotMutex.Unlock() }()
	var service Tgbot
	for _, code := range append(locale.LanguageCodes(), "en-US", "fa-IR") {
		lang := telegramTestLanguage(code)
		if err := locale.InitLocalizer(os.DirFS(".."), lang); err != nil {
			t.Fatal(err)
		}
		for _, command := range []string{"/start", "/status", "/id"} {
			service.answerCommand(&telego.Message{Text: command, From: &telego.User{ID: 1, FirstName: "Ali"}}, 1, false)
			select {
			case text := <-messages:
				if text == "" || !utf8.ValidString(text) || strings.Contains(text, "tgbot.commands.") {
					t.Fatalf("invalid bot response: %q", text)
				}
				if command == "/start" && lang == "fa-IR" && !strings.Contains(text, "سلام") {
					t.Fatalf("Persian greeting missing: %q", text)
				}
			case <-time.After(time.Second):
				t.Fatalf("no response in %s for %s", lang, command)
			}
		}
	}
}

func TestTelegramReloadCancelsReceiverBeforeWaitingForHandler(t *testing.T) {
	client, err := telego.NewBot("123456789:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	if err != nil {
		t.Fatal(err)
	}
	updates := make(chan telego.Update, 1)
	handler, err := th.NewBotHandler(client, updates)
	if err != nil {
		t.Fatal(err)
	}
	receiverCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	entered := make(chan struct{})
	handler.HandleMessage(func(_ *th.Context, _ telego.Message) error { close(entered); <-receiverCtx.Done(); return nil }, th.AnyMessage())
	botWG.Add(1)
	go func() { defer botWG.Done(); _ = handler.Start() }()
	updates <- telego.Update{Message: &telego.Message{Text: "ping"}}
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("handler did not start")
	}
	tgBotMutex.Lock()
	botCancel = cancel
	botHandler = handler
	isRunning = true
	tgBotMutex.Unlock()
	done := make(chan struct{})
	go func() { StopBot(); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		cancel()
		<-done
		t.Fatal("bot reload waited before cancelling receiver")
	}
	if (&Tgbot{}).IsRunning() {
		t.Fatal("receiver remains marked running after shutdown")
	}
}

func TestTelegramRegistersCommandsMenu(t *testing.T) {
	if err := locale.InitLocalizer(os.DirFS(".."), telegramTestLanguage("fa-IR")); err != nil {
		t.Fatal(err)
	}
	requests := make(chan string, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/setMyCommands"):
			var params struct {
				Commands []telego.BotCommand                   `json:"commands"`
				Scope    telego.BotCommandScopeAllPrivateChats `json:"scope"`
			}
			if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
				t.Error(err)
			}
			if params.Scope.Type != telego.ScopeTypeAllPrivateChats {
				t.Errorf("unexpected Telegram command scope: %q", params.Scope.Type)
			}
			var commands []string
			for _, command := range params.Commands {
				commands = append(commands, command.Command)
				if command.Description == "" {
					t.Errorf("missing description for /%s", command.Command)
				}
			}
			requests <- strings.Join(commands, ",")
		case strings.HasSuffix(r.URL.Path, "/setChatMenuButton"):
			var params struct {
				MenuButton telego.MenuButtonCommands `json:"menu_button"`
			}
			if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
				t.Error(err)
			}
			requests <- params.MenuButton.Type
		default:
			t.Errorf("unexpected Telegram request: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"result":true}`))
	}))
	defer server.Close()
	client, err := telego.NewBot("123456789:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", telego.WithAPIServer(server.URL), telego.WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatal(err)
	}
	(&Tgbot{}).trySetBotCommands(client)
	close(requests)
	for _, want := range []string{"start,help,status,id", telego.ButtonTypeCommands} {
		if got := <-requests; got != want {
			t.Fatalf("Telegram request got %q, want %q", got, want)
		}
	}
}

func TestTelegramRepairsChatSpecificWebAppMenuOverride(t *testing.T) {
	const chatID = int64(12345)
	var gotRequest []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var params struct {
			ChatID     int64                     `json:"chat_id"`
			MenuButton telego.MenuButtonCommands `json:"menu_button"`
		}
		if err := json.NewDecoder(r.Body).Decode(&params); err != nil || params.ChatID != chatID {
			t.Errorf("wrong request parameters: %+v, %v", params, err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/getChatMenuButton"):
			gotRequest = append(gotRequest, "get")
			_, _ = w.Write([]byte(`{"ok":true,"result":{"type":"web_app","text":"old","web_app":{"url":"https://example.test/"}}}`))
		case strings.HasSuffix(r.URL.Path, "/setChatMenuButton"):
			gotRequest = append(gotRequest, "set")
			if params.MenuButton.Type != telego.ButtonTypeCommands {
				t.Errorf("wrong menu button: %+v", params.MenuButton)
			}
			_, _ = w.Write([]byte(`{"ok":true,"result":true}`))
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
		}
	}))
	defer server.Close()
	client, err := telego.NewBot("123456789:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", telego.WithAPIServer(server.URL), telego.WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatal(err)
	}
	if err := repairTelegramChatMenu(context.Background(), client, chatID); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(gotRequest, ","); got != "get,set" {
		t.Fatalf("requests = %q", got)
	}
}
