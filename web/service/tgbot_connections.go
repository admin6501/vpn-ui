package service

import (
	"fmt"
	"html"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/mhsanaei/3x-ui/v2/web/global"
	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/skip2/go-qrcode"
)

type TelegramConnectionProfile struct {
	ID     int
	Label  string
	Links  []string
	Fields []TelegramConnectionField
	Files  []TelegramConnectionFile
}

type TelegramConnectionField struct {
	Name, Value string
}

type TelegramConnectionFile struct {
	Name, Content string
	QR            bool
}

// handleTelegramConnectionCallback is shared by the admin and subscriber menus.
// Authorization is rechecked on every click, including a callback from an old message.
func (t *Tgbot) handleTelegramConnectionCallback(query *telego.CallbackQuery, action string, admin bool) bool {
	command, target, _ := strings.Cut(action, " ")
	if command != "connection_clients" && command != "connection_inbounds" && command != "connection_profile" {
		return false
	}
	chat := query.Message.GetChat()
	if chat.Type != telego.ChatTypePrivate || chat.ID != query.From.ID {
		t.sendCallbackAnswerTgBot(query.ID, t.I18nBot("tgbot.noResult"))
		return true
	}
	if command == "connection_clients" {
		t.sendCallbackAnswerTgBot(query.ID, "")
		if admin {
			t.telegramAccountList(chat.ID, "connection_inbounds")
		} else {
			t.telegramUserLinkMenu(chat.ID, query.From.ID, "connection_inbounds")
		}
		return true
	}
	inboundID := 0
	if command == "connection_profile" {
		id, email, _ := strings.Cut(target, " ")
		inboundID, _ = strconv.Atoi(id)
		target = email
	}
	if target == "" || (command == "connection_profile" && inboundID <= 0) || (!admin && !t.canAccessTelegramClient(query.From.ID, target)) {
		t.sendCallbackAnswerTgBot(query.ID, t.I18nBot("tgbot.noResult"))
		return true
	}
	footer := ""
	if !admin {
		brand := t.telegramBrandForLinkedClient(chat.ID, target)
		if !brand.complete() {
			t.sendCallbackAnswerTgBot(query.ID, t.I18nBot("tgbot.noResult"))
			return true
		}
		footer = brand.footer(t.I18nBot("tgbot.supportContact"))
	}
	t.sendCallbackAnswerTgBot(query.ID, "")
	profiles, err := t.telegramConnectionProfiles(target, inboundID)
	if err != nil || len(profiles) == 0 {
		t.SendMsgToTgbot(chat.ID, t.I18nBot("tgbot.noResult"), t.telegramConnectionBack(target, inboundID))
		return true
	}
	if inboundID > 0 {
		t.sendTelegramConnectionProfile(chat.ID, target, profiles[0], footer)
		return true
	}
	for page := range slices.Chunk(profiles, 45) {
		var rows [][]telego.InlineKeyboardButton
		for _, profile := range page {
			rows = append(rows, tu.InlineKeyboardRow(tu.InlineKeyboardButton(profile.Label).
				WithCallbackData(t.encodeQuery(fmt.Sprintf("connection_profile %d %s", profile.ID, target)))))
		}
		back := t.telegramConnectionBack(target, 0)
		rows = append(rows, back.InlineKeyboard...)
		t.sendTelegramMessage(chat.ID, t.I18nBot("tgbot.commands.pleaseChoose")+footer, tu.InlineKeyboard(rows...))
	}
	return true
}

func (t *Tgbot) telegramConnectionBack(email string, inboundID int) *telego.InlineKeyboardMarkup {
	var buttons []telego.InlineKeyboardButton
	if inboundID > 0 {
		buttons = append(buttons, tu.InlineKeyboardButton(t.I18nBot("tgbot.backToInbounds")).
			WithCallbackData(t.encodeQuery("connection_inbounds "+email)))
	}
	buttons = append(buttons, tu.InlineKeyboardButton(t.I18nBot("tgbot.backToClients")).
		WithCallbackData(t.encodeQuery("connection_clients")))
	return tu.InlineKeyboard(tu.InlineKeyboardRow(buttons...))
}

func (t *Tgbot) telegramConnectionProfiles(email string, inboundID int) ([]TelegramConnectionProfile, error) {
	renderer, ok := global.GetSubServer().(interface {
		TelegramAccountConnections(subID, email, host string, inboundID int) ([]TelegramConnectionProfile, error)
	})
	if !ok {
		return nil, nil
	}
	traffic, err := t.telegramAccountTraffic(email)
	if err != nil || traffic == nil || traffic.SubId == "" {
		return nil, err
	}
	urls, _ := t.buildSubscriptionURLs(email)
	host := ""
	if endpoint, err := url.Parse(urls.page); err == nil {
		host = endpoint.Hostname()
	}
	if host == "" {
		host, _ = t.settingService.GetSubDomain()
	}
	if host == "" {
		host, _ = t.settingService.GetWebDomain()
	}
	if host == "" {
		host = hostname
	}
	return renderer.TelegramAccountConnections(traffic.SubId, traffic.Email, host, inboundID)
}

func (t *Tgbot) sendTelegramConnectionProfile(chatID int64, email string, profile TelegramConnectionProfile, footer string) {
	message := "<b>" + html.EscapeString(profile.Label) + "</b>"
	for _, field := range profile.Fields {
		message += "\n" + t.I18nBot("tgbot."+field.Name) + " <code>" + html.EscapeString(field.Value) + "</code>"
	}
	back := t.telegramConnectionBack(email, profile.ID)
	t.sendTelegramMessage(chatID, message+footer, back)
	sendFile := func(content []byte, name string) error {
		params := tu.Document(tu.ID(chatID), tu.FileFromBytes(content, name))
		params.Caption, params.ParseMode = strings.TrimSpace(footer), telego.ModeHTML
		return telegramSendDocument(params)
	}
	if len(profile.Links) == 0 && len(profile.Files) == 0 && len(profile.Fields) == 0 {
		t.SendMsgToTgbot(chatID, t.I18nBot("tgbot.noResult"))
	}
	for i, link := range profile.Links {
		if len(link) < 1200 {
			t.sendTelegramMessage(chatID, "<code>"+html.EscapeString(link)+"</code>"+footer, back)
		} else if err := sendFile([]byte(link), "connection-link.txt"); err != nil {
			t.SendMsgToTgbot(chatID, t.I18nBot("tgbot.answers.errorOperation"))
		}
		if png, err := qrcode.Encode(link, qrcode.Medium, 320); err == nil {
			name := fmt.Sprintf("connection-qr-%d.png", i+1)
			if err := sendFile(png, name); err != nil {
				t.SendMsgToTgbot(chatID, t.I18nBot("tgbot.answers.errorOperation"))
			}
		}
	}
	for i, file := range profile.Files {
		if err := sendFile([]byte(file.Content), file.Name); err != nil {
			t.SendMsgToTgbot(chatID, t.I18nBot("tgbot.answers.errorOperation"))
		}
		if file.QR {
			if png, err := qrcode.Encode(file.Content, qrcode.Medium, 320); err == nil {
				name := fmt.Sprintf("wireguard-qr-%d.png", i+1)
				if err := sendFile(png, name); err != nil {
					t.SendMsgToTgbot(chatID, t.I18nBot("tgbot.answers.errorOperation"))
				}
			}
		}
	}
}
