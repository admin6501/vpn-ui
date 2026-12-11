package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"github.com/mymmrac/telego"
	"github.com/mymmrac/telego/telegoapi"
	tu "github.com/mymmrac/telego/telegoutil"
	"gorm.io/gorm"
)

const campaignMenu = "telegram_campaign"
const campaignHelp = "ارسال پیام\n/campaign own یا /campaign owner:12,client:example\nمتن را از خط بعد بنویسید. مدیر اصلی می‌تواند all را صریحاً انتخاب کند.\n/find برای جست‌وجو، /owners برای فهرست مالک‌ها، /append برای ادامهٔ متن، /preview برای پیش‌نمایش، /confirm برای ارسال و /cancelcampaign برای لغو."

type campaignAccount struct {
	ID          int
	Email       string
	OwnerID     int
	TgID        int64
	ConnectedAt int64
}

const campaignConfirmPrefix = "campaign-confirm:"
const campaignCancelPrefix = "campaign-cancel:"

func (t *Tgbot) sendCampaignConfirmation(chatID int64, draftID int, count int) {
	tgBotMutex.Lock()
	client, running := bot, isRunning
	tgBotMutex.Unlock()
	if client == nil || !running {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	id := strconv.Itoa(draftID)
	_, _ = client.SendMessage(ctx, &telego.SendMessageParams{
		ChatID: tu.ID(chatID),
		Text:   fmt.Sprintf("پیش‌نویس %d · تعداد انتخاب‌شده: %s", draftID, campaignSelectionCount(count)),
		ReplyMarkup: tu.InlineKeyboard(tu.InlineKeyboardRow(
			tu.InlineKeyboardButton("تأیید ارسال").WithCallbackData(campaignConfirmPrefix+id),
			tu.InlineKeyboardButton("لغو").WithCallbackData(campaignCancelPrefix+id),
		)),
	})
}

func (t *Tgbot) handleCampaignConfirmation(query *telego.CallbackQuery) bool {
	action, id, ok := strings.Cut(query.Data, ":")
	if !ok || (action+":" != campaignConfirmPrefix && action+":" != campaignCancelPrefix) {
		return false
	}
	command := "confirm"
	if action+":" == campaignCancelPrefix {
		command = "cancelcampaign"
	}
	t.sendCallbackAnswerTgBot(query.ID, "")
	t.campaignCommand(query.From.ID, command, &telego.Message{Text: "/" + command + " " + id})
	return true
}

func campaignActor(db *gorm.DB, chatID int64) (*model.User, error) {
	if db == nil {
		return nil, gorm.ErrRecordNotFound
	}
	actor, err := telegramManagerActor(db, chatID)
	if err != nil || actor.IsPanelOwner {
		return actor, err
	}
	if TelegramManagerFeatures(db, actor)&(TelegramFeatureSingle|TelegramFeatureGroup|TelegramFeatureReports) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return actor, nil
}

func campaignAccounts(db *gorm.DB, actor *model.User) *gorm.DB {
	q := db.Table("accounts AS a").Select("a.id,a.email,a.tg_id,a.telegram_connected_at AS connected_at,(" + database.VerifiedAccountOwnerSQL + ") AS owner_id").
		Where("(" + database.VerifiedAccountOwnerSQL + ") IS NOT NULL")
	if !actor.IsPanelOwner {
		q = q.Where("("+database.VerifiedAccountOwnerSQL+")=?", actor.Id)
	}
	return q
}

func campaignSendAllowed(db *gorm.DB, actor *model.User, selection string) bool {
	features := TelegramManagerFeatures(db, actor)
	selection = strings.TrimSpace(selection)
	if !strings.Contains(selection, ",") && (strings.HasPrefix(selection, "client:") || strings.HasPrefix(selection, "id:")) {
		return features&TelegramFeatureSingle != 0
	}
	return features&TelegramFeatureGroup != 0
}

func campaignSelection(db *gorm.DB, actor *model.User, selectors string) ([]campaignAccount, error) {
	q := campaignAccounts(db, actor)
	filter := db.Session(&gorm.Session{NewDB: true})
	var count int
	for _, selector := range strings.Split(selectors, ",") {
		selector = strings.TrimSpace(selector)
		var predicate string
		var param any
		switch {
		case selector == "all" && actor.IsPanelOwner:
			predicate = "1=?"
			param = 1
		case selector == "own":
			predicate = "(" + database.VerifiedAccountOwnerSQL + ")=?"
			param = actor.Id
		case actor.IsPanelOwner && strings.HasPrefix(selector, "owner:"):
			id, err := strconv.Atoi(strings.TrimPrefix(selector, "owner:"))
			if err != nil || id <= 0 {
				return nil, errors.New("invalid owner")
			}
			predicate = "(" + database.VerifiedAccountOwnerSQL + ")=?"
			param = id
		case strings.HasPrefix(selector, "id:"):
			id, err := strconv.Atoi(strings.TrimPrefix(selector, "id:"))
			if err != nil || id <= 0 {
				return nil, errors.New("invalid client")
			}
			predicate = "a.id=?"
			param = id
		case strings.HasPrefix(selector, "client:") && strings.TrimSpace(selector[7:]) != "":
			predicate = "LOWER(TRIM(a.email))=?"
			param = accountKey(selector[7:])
		default:
			return nil, errors.New("invalid recipient selector")
		}
		if count == 0 {
			filter = filter.Where(predicate, param)
		} else {
			filter = filter.Or(predicate, param)
		}
		count++
	}
	var result []campaignAccount
	err := q.Where(filter).Order("a.id").Limit(10001).Scan(&result).Error
	if len(result) > 10000 {
		return nil, errors.New("select at most 10,000 accounts per campaign")
	}
	return result, err
}

type campaignPart struct {
	Text     string
	Entities []telego.MessageEntity
}

func campaignTextUnits(s string) int {
	units := 0
	for _, r := range s {
		units++
		if r > 0xffff {
			units++
		}
	}
	return units
}

func campaignParts(text string, firstByte int, entities []telego.MessageEntity) []campaignPart {
	if firstByte >= len(text) {
		return nil
	}
	offset := campaignTextUnits(text[:firstByte])
	body := text[firstByte:]
	var parts []campaignPart
	for len(body) > 0 {
		var n, units int
		for i, r := range body {
			n = i
			width := 1
			if r > 0xffff {
				width = 2
			}
			if units+width > 3000 {
				break
			}
			units += width
			n = i + len(string(r))
		}
		part := campaignPart{Text: body[:n]}
		for _, entity := range entities {
			switch entity.Type {
			case "bold", "italic", "underline", "strikethrough", "text_link", "url", "code", "pre":
			default:
				continue
			}
			start, end := max(entity.Offset, offset), min(entity.Offset+entity.Length, offset+units)
			if end > start {
				entity.Offset, entity.Length = start-offset, end-start
				part.Entities = append(part.Entities, entity)
			}
		}
		parts = append(parts, part)
		offset += units
		body = body[n:]
	}
	return parts
}

func (t *Tgbot) sendCampaignPart(chatID int64, part campaignPart, footer string) error {
	tgBotMutex.Lock()
	client, running := bot, isRunning
	tgBotMutex.Unlock()
	if client == nil || !running {
		return errTelegramBotUnavailable
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	sent, err := client.SendMessage(ctx, &telego.SendMessageParams{
		ChatID: tu.ID(chatID), Text: part.Text + footer, Entities: part.Entities,
	})
	if err == nil && (sent == nil || sent.MessageID <= 0) {
		return errors.New("Telegram did not confirm delivery")
	}
	return err
}

func (t *Tgbot) campaignCommand(chatID int64, command string, msg *telego.Message) {
	db := database.GetDB()
	if db == nil {
		return
	}
	actor, err := campaignActor(db, chatID)
	if err != nil {
		return
	}
	respond := func(text string) {
		for _, part := range campaignParts(text, 0, nil) {
			if err := t.sendCampaignPart(chatID, part, ""); err != nil {
				break
			}
		}
	}
	header, _, hasBody := strings.Cut(msg.Text, "\n")
	_, _, payload := tu.ParseCommandPayload(header)
	arg := strings.TrimSpace(payload)
	switch command {
	case "owners":
		if !actor.IsPanelOwner {
			respond("برای انتخاب همهٔ کلاینت‌های خودتان از own استفاده کنید.")
			return
		}
		var owners []model.User
		if err := db.Select("id", "username", "is_panel_owner", "is_reseller", "is_super_admin", "representative_role_id", "admin_role_id").
			Where("enable AND INSTR(LOWER(username),LOWER(?))>0", arg).Order("is_panel_owner DESC,username").Limit(25).Find(&owners).Error; err != nil {
			respond("فهرست مالک‌ها در دسترس نیست.")
			return
		}
		lines := []string{"کلاینت‌های مستقیم مدیر اصلی: own"}
		for _, owner := range owners {
			if owner.IsPanelOwner {
				continue
			}
			role := "ادمین"
			if owner.IsRepresentativeAccount() {
				role = "نماینده"
			}
			lines = append(lines, fmt.Sprintf("%s · %s · owner:%d", role, owner.Username, owner.Id))
		}
		respond(strings.Join(lines, "\n"))
	case "preview":
		var draft model.TelegramCampaign
		if err := db.Where("actor_id=? AND chat_id=? AND state=?", actor.Id, chatID, "draft").Take(&draft).Error; err != nil {
			respond("پیش‌نویس در دسترس نیست.")
			return
		}
		if !campaignSendAllowed(db, actor, draft.Selection) {
			return
		}
		var parts []campaignPart
		if err := json.Unmarshal([]byte(draft.Parts), &parts); err != nil {
			respond("پیش‌نمایش در دسترس نیست.")
			return
		}
		for _, part := range parts {
			if err := t.sendCampaignPart(chatID, part, ""); err != nil {
				return
			}
		}
		respond(campaignStatus(db, actor.Id, draft.ID))
	case "find":
		var rows []campaignAccount
		if err := campaignAccounts(db, actor).Where("INSTR(LOWER(a.email),LOWER(?))>0", arg).Order("a.email").Limit(30).Scan(&rows).Error; err != nil {
			respond("جست‌وجو انجام نشد.")
			return
		}
		var result []string
		for _, row := range rows {
			result = append(result, fmt.Sprintf("client:%s  (owner:%d)", row.Email, row.OwnerID))
		}
		if len(result) == 0 {
			respond("موردی پیدا نشد.")
			return
		}
		respond(strings.Join(result, "\n"))
	case "campaign", "append":
		parts := campaignParts(msg.Text, len(header)+1, msg.Entities)
		if !hasBody || len(parts) == 0 || strings.TrimSpace(msg.Text[len(header)+1:]) == "" {
			respond(campaignHelp)
			return
		}
		var draft model.TelegramCampaign
		count := 0
		err = database.SnapshotTransaction(db, func(tx *gorm.DB) error {
			if command == "campaign" {
				if !campaignSendAllowed(tx, actor, arg) {
					return gorm.ErrRecordNotFound
				}
				recipients, err := campaignSelection(tx, actor, arg)
				if err != nil {
					return err
				}
				if len(recipients) == 0 {
					return errors.New("empty selection")
				}
				count = len(recipients)
				if err := tx.Model(&model.TelegramCampaign{}).Where("actor_id=? AND state=?", actor.Id, "draft").Update("state", "cancelled").Error; err != nil {
					return err
				}
				draft = model.TelegramCampaign{ActorID: actor.Id, ActorName: actor.Username, ChatID: chatID, Selection: arg, State: "draft"}
				data, err := json.Marshal(parts)
				if err != nil {
					return err
				}
				draft.Parts = string(data)
				if err := tx.Create(&draft).Error; err != nil {
					return err
				}
				return stageCampaignTargets(tx, draft.ID, recipients)
			}
			if err := tx.Where("actor_id=? AND chat_id=? AND state=?", actor.Id, chatID, "draft").Take(&draft).Error; err != nil {
				return err
			}
			if !campaignSendAllowed(tx, actor, draft.Selection) {
				return gorm.ErrRecordNotFound
			}
			var previous []campaignPart
			if err := json.Unmarshal([]byte(draft.Parts), &previous); err != nil {
				return err
			}
			if len(previous)+len(parts) > 10 {
				return errors.New("message has too many parts")
			}
			data, err := json.Marshal(append(previous, parts...))
			if err != nil {
				return err
			}
			return tx.Model(&draft).Update("parts", string(data)).Error
		})
		if err != nil {
			respond("پیش‌نویس ذخیره نشد. گیرندگان و متن را بررسی کنید.")
			return
		}
		for _, part := range parts {
			if err := t.sendCampaignPart(chatID, part, ""); err != nil {
				return
			}
		}
		t.sendCampaignConfirmation(chatID, draft.ID, count)
	case "confirm", "cancelcampaign", "campaignstatus":
		campaignID, pageArg, _ := strings.Cut(arg, " ")
		id, parseErr := strconv.Atoi(campaignID)
		if parseErr != nil || id <= 0 {
			respond("شمارهٔ پیش‌نویس را وارد کنید.")
			return
		}
		if command == "campaignstatus" {
			if TelegramManagerFeatures(db, actor)&TelegramFeatureReports == 0 {
				return
			}
			if pageArg != "" {
				const maxPage = 1000
				page, err := strconv.Atoi(strings.TrimSpace(pageArg))
				if err != nil || page < 1 || page > maxPage {
					return
				}
				respond(t.campaignRecipientStatus(db, actor, id, page))
			} else {
				respond(campaignStatus(db, actor.Id, id) + fmt.Sprintf("\nجزئیات گیرندگان: /campaignstatus %d 1", id))
			}
			return
		}
		if command == "cancelcampaign" {
			r := db.Model(&model.TelegramCampaign{}).Where("id=? AND actor_id=? AND state=?", id, actor.Id, "draft").Update("state", "cancelled")
			if r.Error == nil && r.RowsAffected == 1 {
				respond("پیش‌نویس لغو شد.")
			}
			return
		}
		if err := t.confirmTelegramCampaign(db, actor, chatID, id); err != nil {
			respond("ارسال ثبت نشد. وضعیت یا دسترسی پیش‌نویس را بررسی کنید.")
			return
		}
		respond(fmt.Sprintf("ارسال در صف قرار گرفت. /campaignstatus %d", id))
	}
}

func campaignSelectionCount(count int) string {
	if count == 0 {
		return "مطابق انتخاب قبلی"
	}
	return strconv.Itoa(count)
}

func (t *Tgbot) confirmTelegramCampaign(db *gorm.DB, actor *model.User, chatID int64, id int) error {
	return database.SnapshotTransaction(db, func(tx *gorm.DB) error {
		var draft model.TelegramCampaign
		if err := tx.Where("id=? AND actor_id=? AND chat_id=? AND state=?", id, actor.Id, chatID, "draft").Take(&draft).Error; err != nil {
			return err
		}
		if !campaignSendAllowed(tx, actor, draft.Selection) {
			return gorm.ErrRecordNotFound
		}
		now := time.Now().UnixMilli()
		ready := tx.Model(&model.TelegramCampaignTarget{}).Where("campaign_id=? AND state=?", id, "draft").Update("state", "queued")
		if ready.Error != nil {
			return ready.Error
		}
		fields := map[string]any{"state": "queued", "started_at": now}
		if ready.RowsAffected == 0 {
			fields["state"], fields["finished_at"] = "finished", now
		}
		return tx.Model(&draft).UpdateColumns(fields).Error
	})
}

func stageCampaignTargets(tx *gorm.DB, id int, rows []campaignAccount) error {
	targets := make([]model.TelegramCampaignTarget, 0, len(rows))
	for _, r := range rows {
		target := model.TelegramCampaignTarget{CampaignID: id, AccountID: r.ID, OwnerID: r.OwnerID, ChatID: r.TgID, ConnectedAt: r.ConnectedAt, State: "draft"}
		if r.TgID <= 0 || r.ConnectedAt <= 0 {
			target.State, target.Reason = "failed", "telegram_not_connected"
		}
		targets = append(targets, target)
	}
	return tx.CreateInBatches(targets, 100).Error
}

func campaignStatus(db *gorm.DB, actorID, id int) string {
	var campaign model.TelegramCampaign
	if err := db.Where("id=? AND actor_id=?", id, actorID).Take(&campaign).Error; err != nil {
		return "گزارش در دسترس نیست."
	}
	var stats []struct {
		State, Reason string
		Count         int
	}
	if err := db.Model(&model.TelegramCampaignTarget{}).Select("state,reason,count(*) AS count").
		Where("campaign_id=?", id).Group("state,reason").Order("state,reason").Scan(&stats).Error; err != nil {
		return "گزارش در دسترس نیست."
	}
	var count int
	var details []string
	for _, row := range stats {
		count += row.Count
		details = append(details, fmt.Sprintf("%s %s: %d", row.State, row.Reason, row.Count))
	}
	start, end := "—", "—"
	if campaign.StartedAt > 0 {
		start = (&Tgbot{}).formatMessageTime(time.UnixMilli(campaign.StartedAt))
	}
	if campaign.FinishedAt > 0 {
		end = (&Tgbot{}).formatMessageTime(time.UnixMilli(campaign.FinishedAt))
	}
	return fmt.Sprintf("#%d · %s · %s\n%s\nگیرندگان: %d\n%s\nشروع: %s\nپایان: %s",
		id, campaign.ActorName, campaign.State, campaign.Selection, count, strings.Join(details, "\n"), start, end)
}

func (t *Tgbot) campaignRecipientStatus(db *gorm.DB, actor *model.User, id, page int) string {
	var campaign model.TelegramCampaign
	if err := db.Where("id=? AND actor_id=?", id, actor.Id).Take(&campaign).Error; err != nil {
		return "گزارش در دسترس نیست."
	}
	const pageSize = 10
	var rows []struct {
		model.TelegramCampaignTarget
		Email string
	}
	err := db.Table("telegram_campaign_targets AS target").Select("target.*,a.email").
		Joins("LEFT JOIN accounts a ON a.id=target.account_id AND ("+database.VerifiedAccountOwnerSQL+")=target.owner_id").
		Where("target.campaign_id=?", id).Order("target.id").Limit(pageSize + 1).Offset((page - 1) * pageSize).Scan(&rows).Error
	if err != nil || len(rows) == 0 {
		return "موردی وجود ندارد."
	}
	result := []string{fmt.Sprintf("#%d · صفحهٔ %d", id, page)}
	timestamp := func(value int64) string {
		if value <= 0 {
			return "—"
		}
		return t.formatMessageTime(time.UnixMilli(value))
	}
	for _, row := range rows[:min(len(rows), pageSize)] {
		label := row.Email
		if label == "" {
			label = fmt.Sprintf("#%d", row.AccountID)
		}
		result = append(result, fmt.Sprintf("%s · %s %s\nشروع %s · پایان %s", label, row.State, row.Reason, timestamp(row.StartedAt), timestamp(row.FinishedAt)))
		if row.RetryAfter > 0 {
			result = append(result, fmt.Sprintf("انتظار اعلام‌شدهٔ تلگرام: %d ثانیه", row.RetryAfter))
		}
	}
	if len(rows) > pageSize {
		result = append(result, fmt.Sprintf("/campaignstatus %d %d", id, page+1))
	}
	return strings.Join(result, "\n")
}

func (t *Tgbot) SendTelegramCampaigns() {
	db := database.GetDB()
	if db == nil || !t.IsRunning() {
		return
	}
	now := time.Now().UnixMilli()
	// Only start a write transaction when there is an interrupted delivery.
	// An API call whose outcome may be successful must never be retried.
	var stale model.TelegramCampaignTarget
	if db.Select("id").Where("state='sending' AND next_at<?", now).Take(&stale).Error == nil {
		db.Model(&model.TelegramCampaignTarget{}).Where("state='sending' AND next_at<?", now).
			UpdateColumns(map[string]any{"state": "failed", "reason": "delivery_unconfirmed", "finished_at": now})
		t.finishTelegramCampaigns(db, now)
	}
	var paused model.TelegramCampaignTarget
	if err := db.Select("id").Where("state='queued' AND reason='rate_limited' AND next_at>?", now).Take(&paused).Error; !errors.Is(err, gorm.ErrRecordNotFound) {
		return
	}
	var target model.TelegramCampaignTarget
	if err := db.Where("state='queued' AND next_at<=?", now).Order("id").Take(&target).Error; err != nil {
		return
	}
	res := db.Model(&target).Where("state='queued'").UpdateColumns(map[string]any{
		"state": "sending", "next_at": now + 30000, "started_at": gorm.Expr("CASE WHEN started_at=0 THEN ? ELSE started_at END", now),
	})
	if res.Error != nil || res.RowsAffected != 1 {
		return
	}
	state, reason, next, part, attempts := t.deliverCampaignTarget(db, &target, now)
	var finished int64
	if state != "queued" {
		finished = time.Now().UnixMilli()
	}
	db.Model(&target).Where("state='sending'").UpdateColumns(map[string]any{
		"state": state, "reason": reason, "next_at": next, "part": part, "attempts": attempts,
		"finished_at": finished, "retry_after": target.RetryAfter,
	})
	t.finishTelegramCampaigns(db, now)
}

func (t *Tgbot) deliverCampaignTarget(db *gorm.DB, target *model.TelegramCampaignTarget, now int64) (state, reason string, next int64, part, attempts int) {
	part, attempts = target.Part, target.Attempts
	var campaign model.TelegramCampaign
	if err := db.Take(&campaign, target.CampaignID).Error; err != nil {
		return "failed", "campaign_unavailable", 0, part, attempts
	}
	actor, err := campaignActor(db, campaign.ChatID)
	if err != nil || actor.Id != campaign.ActorID || !campaignSendAllowed(db, actor, campaign.Selection) {
		return "failed", "sender_permission_revoked", 0, part, attempts
	}
	var recipient campaignAccount
	if err := campaignAccounts(db, actor).Where("a.id=?", target.AccountID).Take(&recipient).Error; err != nil ||
		recipient.OwnerID != target.OwnerID || recipient.TgID != target.ChatID || recipient.ConnectedAt != target.ConnectedAt {
		return "failed", "recipient_scope_changed", 0, part, attempts
	}
	brand := t.telegramBrandForOwner(db, recipient.OwnerID)
	if !brand.complete() {
		return "failed", "owner_brand_or_support_missing", 0, part, attempts
	}
	var parts []campaignPart
	if err := json.Unmarshal([]byte(campaign.Parts), &parts); err != nil || part < 0 || part >= len(parts) {
		return "failed", "invalid_message", 0, part, attempts
	}
	footer := "\n\n👤 پشتیبانی: " + brand.Support + "\n\n— " + brand.Name
	err = t.sendCampaignPart(recipient.TgID, parts[part], footer)
	attempts++
	if err == nil {
		part++
		if part == len(parts) {
			return "sent", "", 0, part, attempts
		}
		return "queued", "", now + 1000, part, attempts
	}
	var rejected *telegoapi.Error
	if errors.As(err, &rejected) {
		if rejected.ErrorCode == 429 && rejected.Parameters != nil {
			target.RetryAfter = rejected.Parameters.RetryAfter
		}
		if rejected.ErrorCode == 429 && attempts-part < 4 {
			wait := max(2, 1<<(attempts-part))
			if rejected.Parameters != nil {
				wait = max(wait, rejected.Parameters.RetryAfter)
			}
			return "queued", "rate_limited", time.Now().Add(time.Duration(wait) * time.Second).UnixMilli(), part, attempts
		}
		return "failed", fmt.Sprintf("telegram_%d", rejected.ErrorCode), 0, part, attempts
	}
	if errors.Is(err, errTelegramBotUnavailable) {
		return "queued", "bot_unavailable", now + 30000, part, attempts - 1
	}
	return "failed", "delivery_unconfirmed", 0, part, attempts
}

func (t *Tgbot) finishTelegramCampaigns(db *gorm.DB, now int64) {
	db.Exec(`UPDATE telegram_campaigns SET state='finished',finished_at=?
		WHERE state='queued' AND NOT EXISTS (SELECT 1 FROM telegram_campaign_targets t WHERE t.campaign_id=telegram_campaigns.id AND t.state IN ('queued','sending'))`, now)
}
