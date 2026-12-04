package service

import (
	"context"
	"errors"
	"fmt"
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

const telegramBrandAdvertisement = "brand_advertisement"

func (t *Tgbot) brandAdvertisement() string {
	if database.GetDB() == nil {
		return ""
	}
	text, _ := t.settingService.getString("tgBrandAdvertisement")
	return strings.TrimSpace(text)
}

func (t *Tgbot) telegramBrandSignature() string {
	if database.GetDB() == nil {
		return ""
	}
	name, _ := t.settingService.getString("tgBrandName")
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	return "\n\n— " + html.EscapeString(name)
}

func (t *Tgbot) telegramUserFooter() string {
	support := ""
	if username := t.supportUsername(); username != "" {
		support = "\n\n👤 " + t.I18nBot("tgbot.supportContact") + " " + username
	}
	return support + t.telegramBrandSignature()
}

func (t *Tgbot) supportUsername() string {
	if database.GetDB() == nil {
		return ""
	}
	value, _ := t.settingService.getString("tgSupportUsername")
	username := strings.TrimPrefix(strings.TrimSpace(value), "@")
	if !telegramSupportUsernamePattern.MatchString(username) {
		return ""
	}
	return "@" + html.EscapeString(username)
}

func telegramClientLabel(email string) string {
	return "\n\nاشتراک: " + html.EscapeString(email)
}

const telegramServiceWarning = `🔔 هشدار وضعیت سرویس
سلام، کاربر گرامی 🌹
سرویس شما به حد هشدار نزدیک شده است:
📦 حجم باقی‌مانده: %s
⏳ اعتبار باقی‌مانده: %s
برای جلوگیری از قطع سرویس به دلیل اتمام حجم یا اعتبار، می‌توانید قبل از اتمام سرویس، سرویس بعدی خود را رزرو کنید تا پس از پایان سرویس فعلی، سرویس جدید بدون وقفه فعال شود.%s
با تشکر از همراهی شما ❤️`

const telegramServiceRenewed = `✅ تمدید سرویس با موفقیت انجام شد
سلام، کاربر گرامی 🌹
بسته شما با موفقیت تمدید شد.
📦 حجم بسته: %s
⏳ اعتبار بسته: %s
📅 وضعیت: فعال
سرویس شما با موفقیت تمدید شد و می‌توانید طبق روال معمول از آن استفاده کنید.
برای مشاهده وضعیت سرویس و اطلاعات بیشتر می‌توانید از منوی ربات استفاده کنید.
با تشکر از همراهی شما ❤️%s`

const telegramServiceReserved = `✅ رزرو بسته با موفقیت انجام شد
سلام، کاربر گرامی 🌹
بسته جدید شما با موفقیت رزرو شد.
📦 حجم بسته: %s
⏳ اعتبار بسته: %s
📅 وضعیت: رزرو شده

🔄 این بسته پس از پایان بسته فعلی شما به‌صورت خودکار فعال خواهد شد.
با رزرو بسته، نیازی نیست منتظر پایان کامل سرویس فعلی بمانید و می‌توانید از فعال شدن بسته بعدی بدون وقفه مطمئن باشید.
برای مشاهده وضعیت سرویس و اطلاعات بیشتر می‌توانید از منوی ربات استفاده کنید.
با تشکر از همراهی شما ❤️%s`

func telegramTraffic(amount int64) string {
	if amount < 0 {
		return "نامحدود"
	}
	return common.FormatTraffic(amount)
}

const telegramDay = int64(24 * time.Hour / time.Millisecond)

func telegramValidity(ms int64) string {
	if ms < 0 {
		return "نامحدود"
	}
	if ms == 0 {
		return "پایان‌یافته"
	}
	minutes := (ms + 59999) / 60000
	hours, minutes := minutes/60, minutes%60
	if hours >= 24 {
		return fmt.Sprintf("%d روز و %d ساعت", hours/24, hours%24)
	}
	return fmt.Sprintf("%d ساعت و %d دقیقه", hours, minutes)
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
			if err := db.Select("id,email,tg_id,telegram_connected_at").First(&account, notice.AccountID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					db.Delete(&notice)
				}
				continue
			}
			if account.TelegramConnectedAt <= 0 || account.TgID != notice.TelegramID || account.TelegramConnectedAt > notice.CreatedAt || notice.CreatedAt < now.Add(-telegramRenewalNoticeRetention).UnixMilli() {
				db.Delete(&notice)
				continue
			}
			quota, period := notice.Quota, notice.Duration
			if quota == 0 {
				quota = -1
			}
			if period == 0 {
				if notice.Expiry > notice.CreatedAt {
					period = notice.Expiry - notice.CreatedAt
				} else {
					period = -1
				}
			}
			template := telegramServiceRenewed
			if notice.Reserved {
				template = telegramServiceReserved
			}
			support := ""
			if username := t.supportUsername(); username != "" {
				support = "\n👤 پشتیبانی: " + username
			}
			message := fmt.Sprintf(template, telegramTraffic(quota), telegramValidity(period), support) + telegramClientLabel(account.Email) + t.telegramBrandSignature()
			switch notice.Kind {
			case model.TelegramAutoRenewEnabled:
				message = t.I18nBot("tgbot.autoRenewEnabledNotice") + " " + html.EscapeString(account.Email) + t.telegramUserFooter()
			case model.TelegramAutoRenewCancelled:
				message = t.I18nBot("tgbot.autoRenewCancelledNotice") + " " + html.EscapeString(account.Email) + t.telegramUserFooter()
			}
			if t.sendTelegramMessage(account.TgID, message, t.withMainMenu(nil)) {
				db.Delete(&notice)
			} else {
				db.Model(&notice).Update("attempt_at", now.UnixMilli())
			}
		}
	}
	t.sendServiceWarnings(db, now.UnixMilli(), retryBefore)
}

func telegramWarningLimits(db *gorm.DB) (quota, validity int64) {
	var settings []model.Setting
	db.Where("key IN ?", []string{"tgQuotaWarningGB", "tgExpiryWarningDays"}).Find(&settings)
	gb, days := 1, 1
	for _, setting := range settings {
		if number, err := strconv.Atoi(setting.Value); err == nil {
			number = max(1, min(number, 36500))
			if setting.Key == "tgQuotaWarningGB" {
				gb = number
			} else {
				days = number
			}
		}
	}
	return int64(gb) << 30, int64(days) * telegramDay
}

func (t *Tgbot) sendServiceWarnings(db *gorm.DB, now, retryBefore int64) {
	quotaThreshold, timeThreshold := telegramWarningLimits(db)

	// Each condition is independently rearmed only when the current active package
	// leaves its warning range. A reserved package does not change this data.
	db.Exec(`UPDATE accounts SET telegram_low_quota_sent_to=0
		WHERE telegram_low_quota_sent_to<>0 AND EXISTS (
			SELECT 1 FROM client_traffics t WHERE LOWER(TRIM(t.email))=LOWER(TRIM(accounts.email))
			AND (t.total<=0 OR t.total-COALESCE(t.up,0)-COALESCE(t.down,0)>?))`, quotaThreshold)
	db.Exec(`UPDATE accounts SET telegram_low_time_sent_to=0
		WHERE telegram_low_time_sent_to<>0 AND EXISTS (
			SELECT 1 FROM client_traffics t WHERE LOWER(TRIM(t.email))=LOWER(TRIM(accounts.email))
			AND (t.expiry_time=0 OR (t.expiry_time<0 AND -t.expiry_time>?) OR t.expiry_time>?))`, timeThreshold, now+timeThreshold)

	var warnings []struct {
		ID                     int
		TgID, Volume, Validity int64
		Email                  string
		LowQuota, LowTime      bool
	}
	err := db.Raw(`WITH current AS (
		SELECT a.id, a.email, a.tg_id, a.telegram_low_quota_sent_to, a.telegram_low_time_sent_to,
			CASE WHEN t.total<=0 THEN -1 ELSE MAX(0,t.total-COALESCE(t.up,0)-COALESCE(t.down,0)) END AS volume,
			CASE WHEN t.expiry_time=0 THEN -1 WHEN t.expiry_time<0 THEN -t.expiry_time ELSE MAX(0,t.expiry_time-?) END AS validity
		FROM accounts a JOIN client_traffics t ON LOWER(TRIM(t.email))=LOWER(TRIM(a.email))
		WHERE a.enable AND NOT a.representative_blocked AND a.tg_id>0 AND a.telegram_connected_at>0
			AND a.telegram_low_quota_attempt_at<? AND (a.telegram_low_quota_sent_to<>a.tg_id OR a.telegram_low_time_sent_to<>a.tg_id)
	), flagged AS (
		SELECT *, volume BETWEEN 0 AND ? AS low_quota, validity BETWEEN 0 AND ? AS low_time FROM current
	)
	SELECT id,email,tg_id,volume,validity,low_quota,low_time FROM flagged
	WHERE (low_quota AND telegram_low_quota_sent_to<>tg_id) OR (low_time AND telegram_low_time_sent_to<>tg_id)
	ORDER BY id LIMIT 10`, now, retryBefore, quotaThreshold, timeThreshold).Scan(&warnings).Error
	if err != nil {
		logger.Warningf("Could not read Telegram service warning candidates (%T)", err)
		return
	}
	support := ""
	if username := t.supportUsername(); username != "" {
		support = "\nدر صورت نیاز به راهنمایی یا پشتیبانی:\n👤 " + username
	}
	brand := t.telegramBrandSignature()
	for _, row := range warnings {
		account := db.Table("accounts").Where("id=? AND tg_id=? AND telegram_connected_at>0 AND enable AND telegram_low_quota_attempt_at<?", row.ID, row.TgID, retryBefore)
		if account.UpdateColumn("telegram_low_quota_attempt_at", now).RowsAffected != 1 {
			continue
		}
		message := fmt.Sprintf(telegramServiceWarning, telegramTraffic(row.Volume), telegramValidity(row.Validity), support) + telegramClientLabel(row.Email) + brand
		if t.sendTelegramMessage(row.TgID, message, t.withMainMenu(nil)) {
			sent := map[string]any{"telegram_low_quota_attempt_at": 0}
			if row.LowQuota {
				sent["telegram_low_quota_sent_to"] = row.TgID
			}
			if row.LowTime {
				sent["telegram_low_time_sent_to"] = row.TgID
			}
			db.Table("accounts").Where("id=? AND tg_id=?", row.ID, row.TgID).UpdateColumns(sent)
		}
	}
}
