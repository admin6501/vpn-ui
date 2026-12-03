package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"html"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"github.com/mhsanaei/3x-ui/v2/logger"
	"github.com/mhsanaei/3x-ui/v2/util/common"
	"github.com/mymmrac/telego"
	"github.com/mymmrac/telego/telegoapi"
	tu "github.com/mymmrac/telego/telegoutil"
	"gorm.io/gorm"
)

func (t *Tgbot) sendTelegramMessage(id int64, message string, keyboard *telego.InlineKeyboardMarkup) bool {
	tgBotMutex.Lock()
	client, ctx, running := bot, botRunCtx, isRunning
	tgBotMutex.Unlock()
	if id == 0 || client == nil || !running {
		return false
	}
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	params := &telego.SendMessageParams{ChatID: tu.ID(id), Text: message, ParseMode: "HTML"}
	if keyboard != nil {
		params.ReplyMarkup = keyboard
	}
	_, err := client.SendMessage(ctx, params)
	if err != nil {
		var rejected *telegoapi.Error
		if errors.As(err, &rejected) {
			logger.Warningf("Telegram subscription notification rejected (HTTP API code %d)", rejected.ErrorCode)
		} else {
			logger.Warningf("Telegram subscription notification transport failed (%T)", err)
		}
	}
	return err == nil
}

var telegramSupportUsernamePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{3,30}[A-Za-z0-9]$`)

func (t *Tgbot) telegramSupportButton() *telego.InlineKeyboardButton {
	if database.GetDB() == nil {
		return nil
	}
	value, _ := t.settingService.getString("tgSupportUsername")
	username := strings.TrimPrefix(strings.TrimSpace(value), "@")
	if !telegramSupportUsernamePattern.MatchString(username) {
		return nil
	}
	button := tu.InlineKeyboardButton(t.I18nBot("pages.settings.tgSupportUsername")).WithURL("https://t.me/" + username)
	return &button
}

func (t *Tgbot) telegramNoticeKeyboard() *telego.InlineKeyboardMarkup {
	keyboard := t.withMainMenu(nil)
	if support := t.telegramSupportButton(); support != nil {
		keyboard.InlineKeyboard = append(keyboard.InlineKeyboard, tu.InlineKeyboardRow(*support))
	}
	return keyboard
}

func (t *Tgbot) telegramNoticeText(setting, translated string, fields ...string) string {
	template, _ := t.settingService.getString(setting)
	if strings.TrimSpace(template) == "" {
		return t.I18nBot(translated, fields...)
	}
	if len([]rune(template)) > 1500 {
		template = string([]rune(template)[:1500])
	}
	var replacements []string
	for _, field := range fields {
		name, value, ok := strings.Cut(field, "==")
		if ok {
			placeholder := "{" + strings.ToLower(name) + "}"
			if name == "Name" && !strings.Contains(template, placeholder) {
				template = placeholder + "\n" + template
			}
			replacements = append(replacements, placeholder, value)
		}
	}
	return strings.NewReplacer(replacements...).Replace(html.EscapeString(template))
}

func (t *Tgbot) sendLinkedTelegramAccounts(id int64, key string) {
	rows, err := t.telegramUserAccounts(id)
	if err != nil {
		t.SendMsgToTgbot(id, t.I18nBot("tgbot.wentWrong"), tu.InlineKeyboard())
		return
	}
	if len(rows) == 0 {
		t.SendMsgToTgbot(id, t.I18nBot("tgbot.answers.askToAddUserId", "TgUserID=="+strconv.FormatInt(id, 10)), tu.InlineKeyboard())
		return
	}
	if key == "" && len(rows) == 1 {
		t.SendMsgToTgbot(id, t.clientInfoMsg(rows[0], false, false, true, true, true, false), tu.InlineKeyboard())
		return
	}

	var buttons [][]telego.InlineKeyboardButton
	for _, row := range rows {
		sum := sha256.Sum256([]byte(accountKey(row.Email)))
		token := hex.EncodeToString(sum[:16])
		if key == token {
			t.SendMsgToTgbot(id, t.clientInfoMsg(row, false, false, true, true, true, false), tu.InlineKeyboard())
			return
		}
		buttons = append(buttons, tu.InlineKeyboardRow(tu.InlineKeyboardButton(row.Email).WithCallbackData("vpnui_usage:"+token)))
	}
	if key != "" {
		t.SendMsgToTgbot(id, t.I18nBot("tgbot.noResult"), tu.InlineKeyboard())
		return
	}
	for len(buttons) > 0 {
		size := min(len(buttons), 30)
		t.SendMsgToTgbot(id, t.I18nBot("tgbot.commands.pleaseChoose"), tu.InlineKeyboard(buttons[:size]...))
		buttons = buttons[size:]
	}
}

const telegramRenewalNoticeRetention = 7 * 24 * time.Hour

func PruneTelegramRenewalNotices(now time.Time) error {
	return database.GetDB().Where("created_at < ?", now.Add(-telegramRenewalNoticeRetention).UnixMilli()).
		Delete(&model.TelegramRenewalNotice{}).Error
}

func (t *Tgbot) SendSubscriptionNotices() {
	if !t.IsRunning() {
		return
	}
	db := database.GetDB()
	now := time.Now()
	retryBefore := now.Add(-2 * time.Minute).UnixMilli()
	var renewals []model.TelegramRenewalNotice
	if err := db.Where("attempt_at < ?", retryBefore).Order("id").Limit(10).Find(&renewals).Error; err == nil {
		for _, notice := range renewals {
			var account model.Account
			if err := db.Select("id,email,tg_id").First(&account, notice.AccountID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					db.Delete(&notice)
				}
				continue
			}
			if account.TgID != notice.TelegramID || notice.CreatedAt < now.Add(-telegramRenewalNoticeRetention).UnixMilli() {
				db.Delete(&notice)
				continue
			}
			quota, expiry := t.I18nBot("tgbot.unlimited"), t.I18nBot("tgbot.unlimited")
			if notice.Quota > 0 {
				quota = common.FormatTraffic(notice.Quota)
			}
			if notice.Expiry > 0 {
				expiry = time.UnixMilli(notice.Expiry).Format("2006-01-02 15:04 MST")
			}
			message := t.telegramNoticeText("tgRenewalMessage", "tgbot.messages.renewedPackage", "Name=="+html.EscapeString(account.Email), "Quota=="+quota, "Expiry=="+expiry)
			if t.sendTelegramMessage(account.TgID, message, t.telegramNoticeKeyboard()) {
				db.Delete(&notice)
			} else {
				db.Model(&notice).Update("attempt_at", now.UnixMilli())
			}
		}
	}
	const threshold = int64(1 << 30)
	// Re-arm after an extension or a traffic reset. A zero quota is unlimited.
	db.Exec(`UPDATE accounts SET telegram_low_quota_sent_to=0, telegram_low_quota_attempt_at=0
		WHERE (telegram_low_quota_sent_to<>0 OR telegram_low_quota_attempt_at<>0) AND EXISTS (
			SELECT 1 FROM client_traffics t WHERE LOWER(TRIM(t.email))=LOWER(TRIM(accounts.email))
			AND (t.total<=0 OR t.total-COALESCE(t.up,0)-COALESCE(t.down,0)>?))`, threshold)
	var low []struct {
		ID        int
		Email     string
		TgID      int64
		Remaining int64
	}
	if err := db.Table("accounts a").
		Select("a.id,a.email,a.tg_id,MAX(0,t.total-COALESCE(t.up,0)-COALESCE(t.down,0)) AS remaining").
		Joins("JOIN client_traffics t ON LOWER(TRIM(t.email))=LOWER(TRIM(a.email))").
		Where("a.tg_id>0 AND a.tg_id<>a.telegram_low_quota_sent_to AND a.telegram_low_quota_attempt_at<?", retryBefore).
		Where("a.enable AND NOT a.representative_blocked AND (t.expiry_time<=0 OR t.expiry_time>?)", now.UnixMilli()).
		Where("t.total>0 AND t.total-COALESCE(t.up,0)-COALESCE(t.down,0)<=?", threshold).
		Order("a.id").Limit(10).Scan(&low).Error; err != nil {
		return
	}
	for _, row := range low {
		if db.Table("accounts").Where("id=? AND tg_id=? AND telegram_low_quota_sent_to<>?", row.ID, row.TgID, row.TgID).
			UpdateColumn("telegram_low_quota_attempt_at", now.UnixMilli()).RowsAffected != 1 {
			continue
		}
		message := t.telegramNoticeText("tgLowQuotaMessage", "tgbot.messages.clientLowQuota", "Name=="+html.EscapeString(row.Email), "Remaining=="+common.FormatTraffic(row.Remaining))
		if t.sendTelegramMessage(row.TgID, message, t.telegramNoticeKeyboard()) {
			db.Table("accounts").Where("id=? AND tg_id=?", row.ID, row.TgID).UpdateColumn("telegram_low_quota_sent_to", row.TgID)
		}
	}
}
