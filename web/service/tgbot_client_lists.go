package service

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"github.com/mhsanaei/3x-ui/v2/logger"
	"github.com/mhsanaei/3x-ui/v2/util/common"
	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
)

const telegramClientColumnSize = 25
const telegramClientPageSize = 3 * telegramClientColumnSize

type telegramListedClient struct {
	email string
	hint  string
}

func (t *Tgbot) telegramNearEndClients(now time.Time) ([]telegramListedClient, error) {
	var quota, validity []ClientThresholdRow
	err := lowQuotaQuery(now).Where("t.enable").Select("a.id,a.email," + lowQuotaRemainingSQL + " AS remaining").Order("a.id").Scan(&quota).Error
	if err != nil {
		return nil, err
	}
	err = lowValidityQuery(now).Where("COALESCE(t.enable,a.enable) AND "+thresholdExpirySQL+"<?", now.Add(24*time.Hour).UnixMilli()).
		Select("a.id,a.email," + thresholdExpirySQL + " AS expiry_time").Order("a.id").Scan(&validity).Error
	if err != nil {
		return nil, err
	}
	result := make([]telegramListedClient, 0, len(quota)+len(validity))
	index := make(map[int]int, len(quota))
	for _, row := range quota {
		index[row.ID] = len(result)
		result = append(result, telegramListedClient{row.Email, common.FormatTraffic(row.Remaining)})
	}
	for _, row := range validity {
		remaining := time.UnixMilli(row.ExpiryTime).Sub(now)
		minutes := int(remaining / time.Minute)
		hint := fmt.Sprintf("%dm", minutes)
		if minutes >= 60 {
			hint = fmt.Sprintf("%dh%02dm", minutes/60, minutes%60)
		} else if minutes == 0 {
			hint = "<1m"
		}
		if i, ok := index[row.ID]; ok {
			result[i].hint += " / " + hint
		} else {
			result = append(result, telegramListedClient{row.Email, hint})
		}
	}
	return result, nil
}

func telegramListAllowed(kind string, admin bool) bool {
	switch kind {
	case "online", "sorted", "near", "report":
		return admin
	case "usage", "subscription", "links", "qr", "connection":
		return true
	}
	return admin && telegramListInbound(kind) > 0
}

func telegramListInbound(kind string) int {
	value, ok := strings.CutPrefix(kind, "inbound")
	if !ok {
		return 0
	}
	id, _ := strconv.Atoi(value)
	return id
}

func (t *Tgbot) telegramListClients(kind string, userID int64, admin bool) ([]telegramListedClient, error) {
	if !telegramListAllowed(kind, admin) {
		return nil, nil
	}
	var rows []telegramListedClient
	switch {
	case kind == "near":
		return t.telegramNearEndClients(time.Now())
	case kind == "online":
		emails := slices.Clone(t.inboundService.GetOnlineClients())
		slices.Sort(emails)
		for _, email := range emails {
			rows = append(rows, telegramListedClient{email: email})
		}
	case telegramListInbound(kind) > 0:
		inbound, err := t.inboundService.GetInbound(telegramListInbound(kind))
		if err != nil {
			return nil, err
		}
		if err := t.inboundService.attachClientStats(database.GetDB(), []*model.Inbound{inbound}); err != nil {
			return nil, err
		}
		for _, client := range inbound.ClientStats {
			rows = append(rows, telegramListedClient{email: client.Email})
		}
	case admin:
		accounts, err := t.telegramReportAccounts()
		if err != nil {
			return nil, err
		}
		if kind == "sorted" {
			slices.SortStableFunc(accounts, func(a, b telegramReportAccount) int {
				return cmp.Compare(b.traffic.Up+b.traffic.Down, a.traffic.Up+a.traffic.Down)
			})
		}
		warning := t.telegramWarningThresholds()
		for _, account := range accounts {
			traffic := account.traffic
			if kind == "report" && (!traffic.Enable || !warning.near(traffic.ExpiryTime, traffic.Total, traffic.Up+traffic.Down)) {
				continue
			}
			rows = append(rows, telegramListedClient{email: traffic.Email})
		}
	default:
		accounts, err := t.telegramUserAccounts(userID)
		if err != nil {
			return nil, err
		}
		for _, account := range accounts {
			rows = append(rows, telegramListedClient{email: account.Email})
		}
	}
	return rows, nil
}

func (t *Tgbot) telegramClientButtons(clients []telegramListedClient, kind string, page int) ([][]telego.InlineKeyboardButton, int, int) {
	pages := max(1, (len(clients)+telegramClientPageSize-1)/telegramClientPageSize)
	page = min(max(0, page), pages-1)
	start := page * telegramClientPageSize
	visible := clients[start:min(start+telegramClientPageSize, len(clients))]
	var rows [][]telego.InlineKeyboardButton
	// Telegram paints keyboard rows. Read one entry from each vertical block
	// to preserve the ranking from top to bottom within a column.
	for row := 0; row < min(telegramClientColumnSize, len(visible)); row++ {
		var buttons []telego.InlineKeyboardButton
		for i := row; i < len(visible); i += telegramClientColumnSize {
			client := visible[i]
			label := client.email
			if client.hint != "" {
				label += " · " + client.hint
			}
			buttons = append(buttons, tu.InlineKeyboardButton(label).
				WithCallbackData(t.encodeQuery(fmt.Sprintf("client_pick %s %d %s", kind, page, client.email))))
		}
		rows = append(rows, buttons)
	}
	var navigation []telego.InlineKeyboardButton
	if page > 0 {
		navigation = append(navigation, tu.InlineKeyboardButton(t.I18nBot("tgbot.previousClientPage")).
			WithCallbackData(fmt.Sprintf("client_page %s %d", kind, page-1)))
	}
	if kind == "online" || kind == "near" {
		navigation = append(navigation, tu.InlineKeyboardButton(t.I18nBot("tgbot.buttons.refresh")).
			WithCallbackData(fmt.Sprintf("client_page %s %d", kind, page)))
	}
	if page+1 < pages {
		navigation = append(navigation, tu.InlineKeyboardButton(t.I18nBot("tgbot.nextClientPage")).
			WithCallbackData(fmt.Sprintf("client_page %s %d", kind, page+1)))
	}
	if len(navigation) > 0 {
		rows = append(rows, navigation)
	}
	return rows, page, pages
}

func (t *Tgbot) showTelegramClientList(chatID, userID int64, admin bool, kind string, page, messageID int) {
	clients, err := t.telegramListClients(kind, userID, admin)
	var text string
	var keyboard *telego.InlineKeyboardMarkup
	if err != nil {
		logger.Warning("Telegram client list:", err)
		text = t.I18nBot("tgbot.answers.errorOperation")
	} else if len(clients) == 0 {
		text = t.I18nBot("tgbot.clientListEmpty")
		if !admin {
			text = t.I18nBot("tgbot.answers.askToAddUserId", "TgUserID=="+strconv.FormatInt(userID, 10))
		}
	} else {
		rows, current, total := t.telegramClientButtons(clients, kind, page)
		title := t.I18nBot("tgbot.commands.pleaseChoose")
		switch kind {
		case "online":
			title = t.I18nBot("tgbot.buttons.onlines")
		case "near":
			title = t.I18nBot("tgbot.nearEndList")
		case "sorted":
			title = t.I18nBot("tgbot.buttons.SortedTrafficUsageReport")
		}
		text = fmt.Sprintf("%s\n%s %d\n%s %d / %d", strings.TrimSpace(title),
			t.I18nBot("tgbot.clientListCount"), len(clients),
			t.I18nBot("tgbot.clientListPage"), current+1, total)
		keyboard = tu.InlineKeyboard(rows...)
	}
	if messageID > 0 {
		if !admin {
			text += t.telegramBrandForChat(chatID).footer(t.I18nBot("tgbot.supportContact"))
		}
		t.editMessageTgBot(chatID, messageID, text, keyboard)
		return
	}
	if keyboard == nil {
		keyboard = tu.InlineKeyboard()
	}
	t.SendMsgToTgbot(chatID, text, keyboard)
}

func (t *Tgbot) handleTelegramClientListCallback(query *telego.CallbackQuery, action string, admin bool) bool {
	command, target, _ := strings.Cut(action, " ")
	if command != "client_page" && command != "client_pick" {
		return false
	}
	kind, target, _ := strings.Cut(target, " ")
	pageText, email, _ := strings.Cut(target, " ")
	page, err := strconv.Atoi(pageText)
	chat := query.Message.GetChat()
	if err != nil || page < 0 || !telegramListAllowed(kind, admin) ||
		(!admin && (chat.Type != telego.ChatTypePrivate || chat.ID != query.From.ID)) {
		t.sendCallbackAnswerTgBot(query.ID, t.I18nBot("tgbot.noResult"))
		return true
	}
	if command == "client_page" {
		t.sendCallbackAnswerTgBot(query.ID, "")
		t.showTelegramClientList(chat.ID, query.From.ID, admin, kind, page, query.Message.GetMessageID())
		return true
	}
	if email == "" || (!admin && !t.canAccessTelegramClient(query.From.ID, email)) {
		t.sendCallbackAnswerTgBot(query.ID, t.I18nBot("tgbot.noResult"))
		return true
	}
	// The panel lookup is live, and the subscriber's ownership was just checked.
	traffic, err := t.telegramAccountTraffic(email)
	if err != nil || traffic == nil {
		t.sendCallbackAnswerTgBot(query.ID, t.I18nBot("tgbot.noResult"))
		return true
	}
	t.sendCallbackAnswerTgBot(query.ID, "")
	back := tu.InlineKeyboardButton(t.I18nBot("tgbot.backToClients")).
		WithCallbackData(fmt.Sprintf("client_page %s %d", kind, page))
	refresh := tu.InlineKeyboardButton(t.I18nBot("tgbot.buttons.refresh")).WithCallbackData(t.encodeQuery(action))
	var keyboard *telego.InlineKeyboardMarkup
	if admin {
		keyboard = t.telegramAdminClientKeyboard(traffic.Email, refresh)
	} else {
		keyboard = tu.InlineKeyboard(tu.InlineKeyboardRow(refresh))
	}
	var buttonLabel, targetAction string
	switch kind {
	case "subscription":
		buttonLabel, targetAction = "subscription.title", "client_sub_links"
	case "connection":
		buttonLabel, targetAction = "tgbot.connectionMenu", "connection_inbounds"
	case "links":
		buttonLabel, targetAction = "subscription.individualLinks", "client_individual_links"
	case "qr":
		buttonLabel, targetAction = "qrCode", "client_qr_links"
	}
	if targetAction != "" {
		button := tu.InlineKeyboardButton(t.I18nBot(buttonLabel)).WithCallbackData(t.encodeQuery(targetAction + " " + traffic.Email))
		if !admin || kind == "links" || kind == "qr" {
			keyboard.InlineKeyboard = append(keyboard.InlineKeyboard, tu.InlineKeyboardRow(button))
		}
	}
	keyboard.InlineKeyboard = append(keyboard.InlineKeyboard, tu.InlineKeyboardRow(back))
	text := t.clientInfoMsg(traffic, true, true, true, true, true, true)
	if !admin {
		brand := t.telegramBrandForLinkedClient(chat.ID, traffic.Email)
		text += brand.footer(t.I18nBot("tgbot.supportContact"))
		if brand.Advertisement != "" {
			keyboard.InlineKeyboard = append(keyboard.InlineKeyboard, tu.InlineKeyboardRow(
				tu.InlineKeyboardButton(t.I18nBot("tgbot.buttons.brandAdvertisement")).
					WithCallbackData(t.encodeQuery("client_advertisement "+traffic.Email)),
			))
		}
	}
	t.editMessageTgBot(chat.ID, query.Message.GetMessageID(), text, keyboard)
	return true
}
