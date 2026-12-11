package service

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
)

const campaignPickerPrefix = "campaign-pick:"
const campaignPickerPage = 8

type telegramCampaignPicker struct {
	actorID      int
	selected     map[string]bool
	expires      time.Time
	mode, search string
	page         int
}

func (t *Tgbot) handleCampaignPicker(query *telego.CallbackQuery, pickers map[int64]*telegramCampaignPicker) bool {
	action, isPicker := strings.CutPrefix(query.Data, campaignPickerPrefix)
	if !isPicker && query.Data != campaignMenu {
		return false
	}
	chatID := query.From.ID
	t.sendCallbackAnswerTgBot(query.ID, "")
	db := database.GetDB()
	actor, err := campaignActor(db, chatID)
	if err != nil || TelegramManagerFeatures(db, actor)&(TelegramFeatureSingle|TelegramFeatureGroup) == 0 {
		delete(pickers, chatID)
		return true
	}
	picker := pickers[chatID]
	if query.Data == campaignMenu {
		now := time.Now()
		for id, entry := range pickers {
			if !now.Before(entry.expires) {
				delete(pickers, id)
			}
		}
		picker = &telegramCampaignPicker{actorID: actor.Id, selected: map[string]bool{}, expires: now.Add(20 * time.Minute)}
		pickers[chatID] = picker
	} else if picker == nil || picker.actorID != actor.Id || !time.Now().Before(picker.expires) {
		delete(pickers, chatID)
		return true
	}
	switch action {
	case "cancel":
		delete(pickers, chatID)
		t.SendAnswer(chatID, "انتخاب گیرندگان لغو شد.", checkAdmin(chatID))
		return true
	case "search":
		picker.mode = "search"
		t.sendTelegramMessage(chatID, "نام یا ایمیل کلاینت را بنویسید.", t.withMainMenu(nil))
		return true
	case "compose":
		if len(picker.selected) == 0 {
			return true
		}
		picker.mode = "compose"
		t.sendTelegramMessage(chatID, "متن پیام را بنویسید. پیش از ارسال آن را می‌توانید بررسی و تأیید کنید.", t.withMainMenu(nil))
		return true
	case "clients", "owners":
		picker.mode, picker.page, picker.search = action, 0, ""
	case "next":
		picker.page++
	case "prev":
		picker.page = max(0, picker.page-1)
	default:
		if selector, ok := strings.CutPrefix(action, "toggle:"); ok &&
			!strings.Contains(selector, ",") &&
			(selector == "own" || selector == "all" || strings.HasPrefix(selector, "id:") || strings.HasPrefix(selector, "owner:")) {
			switch {
			case picker.selected[selector]:
				delete(picker.selected, selector)
			case len(picker.selected) < 100:
				features := TelegramManagerFeatures(db, actor)
				if features&TelegramFeatureGroup == 0 {
					if !strings.HasPrefix(selector, "id:") {
						break
					}
					clear(picker.selected)
				}
				if rows, err := campaignSelection(db, actor, selector); err == nil && len(rows) > 0 {
					picker.selected[selector] = true
				}
			}
		}
	}
	t.showCampaignPicker(chatID, query.Message.GetMessageID(), actor, picker)
	return true
}

func (t *Tgbot) showCampaignPicker(chatID int64, messageID int, actor *model.User, picker *telegramCampaignPicker) {
	button := func(label, action string) telego.InlineKeyboardButton {
		return tu.InlineKeyboardButton(label).WithCallbackData(campaignPickerPrefix + action)
	}
	toggle := func(label, selector string) []telego.InlineKeyboardButton {
		if picker.selected[selector] {
			label = "✓ " + label
		}
		return tu.InlineKeyboardRow(button(label, "toggle:"+selector))
	}
	var rows [][]telego.InlineKeyboardButton
	if TelegramManagerFeatures(database.GetDB(), actor)&TelegramFeatureGroup != 0 {
		rows = append(rows, toggle("همهٔ کلاینت‌های خودم", "own"))
	}
	if actor.IsPanelOwner {
		rows = append(rows, toggle("همهٔ کلاینت‌های پنل", "all"), tu.InlineKeyboardRow(button("مدیران و نماینده‌ها", "owners")))
	}
	rows = append(rows, tu.InlineKeyboardRow(button("کلاینت‌ها", "clients"), button("جست‌وجو", "search")))
	db := database.GetDB()
	more := false
	offset := picker.page * campaignPickerPage
	if picker.mode == "owners" && actor.IsPanelOwner {
		var owners []model.User
		if err := db.Where("enable AND NOT is_panel_owner").Order("username,id").Offset(offset).Limit(campaignPickerPage + 1).Find(&owners).Error; err == nil {
			more = len(owners) > campaignPickerPage
			for _, owner := range owners[:min(len(owners), campaignPickerPage)] {
				rows = append(rows, toggle(owner.Username, "owner:"+strconv.Itoa(owner.Id)))
			}
		}
	} else if picker.mode == "clients" {
		var clients []campaignAccount
		if err := campaignAccounts(db, actor).Where("INSTR(LOWER(a.email),LOWER(?))>0", picker.search).Order("a.email,a.id").
			Offset(offset).Limit(campaignPickerPage + 1).Scan(&clients).Error; err == nil {
			more = len(clients) > campaignPickerPage
			for _, client := range clients[:min(len(clients), campaignPickerPage)] {
				rows = append(rows, toggle(client.Email, "id:"+strconv.Itoa(client.ID)))
			}
		}
	}
	var nav []telego.InlineKeyboardButton
	if picker.page > 0 {
		nav = append(nav, button("قبلی", "prev"))
	}
	if more {
		nav = append(nav, button("بعدی", "next"))
	}
	if len(nav) > 0 {
		rows = append(rows, nav)
	}
	if len(picker.selected) > 0 {
		rows = append(rows, tu.InlineKeyboardRow(button("نوشتن پیام", "compose")))
	}
	rows = append(rows, tu.InlineKeyboardRow(button("لغو", "cancel")))
	title := fmt.Sprintf("گیرندگان پیام را انتخاب کنید. انتخاب‌ها: %d", len(picker.selected))
	keyboard := tu.InlineKeyboard(rows...)
	if messageID > 0 {
		t.editMessageTgBot(chatID, messageID, title, keyboard)
		return
	}
	t.sendTelegramMessage(chatID, title, keyboard)
}

func (t *Tgbot) receiveCampaignPickerMessage(message telego.Message, pickers map[int64]*telegramCampaignPicker) bool {
	if message.From == nil || message.Chat.ID != message.From.ID || message.Text == "" {
		return false
	}
	chatID := message.Chat.ID
	picker := pickers[chatID]
	if picker == nil || (picker.mode != "search" && picker.mode != "compose") {
		return false
	}
	actor, err := campaignActor(database.GetDB(), chatID)
	if err != nil || actor.Id != picker.actorID || !time.Now().Before(picker.expires) {
		delete(pickers, chatID)
		return false
	}
	if picker.mode == "search" {
		search := strings.TrimSpace(message.Text)
		if search == "" || utf8.RuneCountInString(search) > 160 {
			return true
		}
		picker.mode, picker.search, picker.page = "clients", search, 0
		t.showCampaignPicker(chatID, 0, actor, picker)
		return true
	}
	selectors := make([]string, 0, len(picker.selected))
	for selector := range picker.selected {
		selectors = append(selectors, selector)
	}
	sort.Strings(selectors)
	header := "/campaign " + strings.Join(selectors, ",") + "\n"
	message.Text = header + message.Text
	message.Entities = append([]telego.MessageEntity(nil), message.Entities...)
	for i := range message.Entities {
		message.Entities[i].Offset += campaignTextUnits(header)
	}
	delete(pickers, chatID)
	t.campaignCommand(chatID, "campaign", &message)
	return true
}
