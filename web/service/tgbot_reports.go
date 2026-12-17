package service

import (
	"fmt"
	"html"
	"slices"
	"strings"
	"time"

	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"github.com/mhsanaei/3x-ui/v2/logger"
	"github.com/mhsanaei/3x-ui/v2/util/common"
	"github.com/mhsanaei/3x-ui/v2/xray"
)

type telegramReportAccount struct {
	traffic    xray.ClientTraffic
	telegramID int64
}

func (t *Tgbot) telegramReportAccounts() ([]telegramReportAccount, error) {
	db := database.GetDB()
	var accounts []model.Account
	if err := db.Select("email", "sub_id", "uuid", "tg_id", "total_gb", "expiry_time", "enable", "representative_blocked").
		Order("id").Find(&accounts).Error; err != nil {
		return nil, err
	}
	var counters []xray.ClientTraffic
	if err := db.Order("id").Find(&counters).Error; err != nil {
		return nil, err
	}
	usage := make(map[string]xray.ClientTraffic, len(counters))
	for _, counter := range counters {
		usage[accountKey(counter.Email)] = counter
	}

	rows := make(map[string]telegramReportAccount, len(accounts))
	canonical := make(map[string]bool, len(accounts))
	for i := range accounts {
		account := &accounts[i]
		key := accountKey(account.Email)
		canonical[key] = true
		rows[key] = telegramReportAccount{telegramEffectiveTraffic(account, usage[key]), account.TgID}
	}

	// Older installs may still have an account recorded only in inbound settings.
	var inbounds []model.Inbound
	if err := db.Select("id", "settings").Order("id").Find(&inbounds).Error; err != nil {
		return nil, err
	}
	for i := range inbounds {
		clients, _ := t.inboundService.GetClients(&inbounds[i])
		for _, client := range clients {
			key := accountKey(client.Email)
			if key == "" || canonical[key] {
				continue
			}
			if row, exists := rows[key]; exists {
				if row.telegramID != client.TgID {
					row.telegramID = 0
					rows[key] = row
				}
				continue
			}
			counter := usage[key]
			counter.Email, counter.UUID, counter.SubId = client.Email, client.ID, client.SubID
			if counter.Id == 0 {
				counter.Enable, counter.Total, counter.ExpiryTime = client.Enable, client.TotalGB, client.ExpiryTime
			}
			rows[key] = telegramReportAccount{counter, client.TgID}
		}
	}
	result := make([]telegramReportAccount, 0, len(rows))
	for _, row := range rows {
		result = append(result, row)
	}
	slices.SortFunc(result, func(a, b telegramReportAccount) int {
		return strings.Compare(accountKey(a.traffic.Email), accountKey(b.traffic.Email))
	})
	return result, nil
}

type telegramWarningThreshold struct {
	now, expiry, traffic int64
}

func (t *Tgbot) telegramWarningThresholds() telegramWarningThreshold {
	warning := telegramWarningThreshold{now: time.Now().UnixMilli()}
	if traffic, err := t.settingService.GetTrafficDiff(); err == nil && traffic > 0 {
		warning.traffic = int64(traffic) * (1 << 30)
	}
	if expiry, err := t.settingService.GetExpireDiff(); err == nil && expiry > 0 {
		warning.expiry = int64(expiry) * (24 * time.Hour).Milliseconds()
	}
	return warning
}

func (w telegramWarningThreshold) near(expiry, total, used int64) bool {
	return (expiry > 0 && expiry-w.now < w.expiry) || (total > 0 && total-used < w.traffic)
}

type telegramWarningReport struct {
	disabled int
	expiring []xray.ClientTraffic
}

func (w telegramWarningThreshold) recipients(accounts []telegramReportAccount) map[int64]telegramWarningReport {
	reports := make(map[int64]telegramWarningReport)
	for _, account := range accounts {
		id := account.telegramID
		if id <= 0 || checkAdmin(id) {
			continue
		}
		report := reports[id]
		traffic := account.traffic
		if !traffic.Enable {
			report.disabled++
		} else if w.near(traffic.ExpiryTime, traffic.Total, traffic.Up+traffic.Down) {
			report.expiring = append(report.expiring, traffic)
		}
		reports[id] = report
	}
	for id, report := range reports {
		if len(report.expiring) == 0 {
			delete(reports, id)
		}
	}
	return reports
}

// Public subscription URLs render all memberships sharing their token.
func (t *Tgbot) telegramSubscriptionOwnedBy(email string, id int64) bool {
	if id <= 0 {
		return false
	}
	accounts, err := t.telegramReportAccounts()
	if err != nil {
		return false
	}
	owners := make(map[string]int64, len(accounts))
	var token string
	for _, account := range accounts {
		key := accountKey(account.traffic.Email)
		owners[key] = account.telegramID
		if key == accountKey(email) && account.telegramID == id {
			token = account.traffic.SubId
		}
	}
	if token == "" {
		return false
	}
	var members []string
	err = database.GetDB().Raw(`SELECT DISTINCT json_extract(client.value, '$.email')
		FROM inbounds, json_each(CASE WHEN json_valid(inbounds.settings)
			THEN json_extract(inbounds.settings, '$.clients') END) AS client
		WHERE CASE WHEN client.type = 'object'
			THEN json_extract(client.value, '$.subId') END = ?`, token).Scan(&members).Error
	if err != nil || len(members) == 0 {
		return false
	}
	for _, member := range members {
		if owners[accountKey(member)] != id {
			return false
		}
	}
	return true
}

// telegramBackupReport exports the two Activity lists as seen by the panel owner.
func (t *Tgbot) telegramBackupReport(now time.Time) []string {
	title := t.I18nBot("tgbot.messages.backupTime", "Time=="+t.formatMessageTime(now))
	serverName, _ := t.settingService.GetServerName()
	if strings.TrimSpace(serverName) == "" {
		serverName = hostname
	}
	title += "\n" + t.I18nBot("tgbot.messages.hostname", "Hostname=="+html.EscapeString(serverName))
	var owner model.User
	ownerErr := database.GetDB().Where("is_panel_owner OR is_super_admin").
		Order("is_panel_owner DESC, id ASC").First(&owner).Error
	var quota, validity []ClientThresholdRow
	quotaErr, validityErr := ownerErr, ownerErr
	if ownerErr == nil {
		quota, quotaErr = clientThresholdRows(&owner, now, false, 0, 0)
		validity, validityErr = clientThresholdRows(&owner, now, true, 0, 0)
	}

	messages := []string{strings.TrimSpace(title)}
	appendLine := func(line string) {
		index := len(messages) - 1
		limit := 950 // Telegram document captions allow 1024 characters.
		if index > 0 {
			limit = 1900 // keep a continuation intact in SendMsgToTgbot.
		}
		if len(messages[index])+len(line)+1 <= limit {
			messages[index] += "\n" + line
		} else {
			messages = append(messages, line)
		}
	}
	if schedule, err := t.settingService.GetTgbotRuntime(); err == nil && schedule != "" {
		appendLine(strings.TrimSpace(t.I18nBot("tgbot.messages.report", "RunTime=="+html.EscapeString(schedule))))
	}
	inbounds, err := t.inboundService.GetAllInbounds()
	if err == nil {
		active := 0
		for _, inbound := range inbounds {
			if inbound.Enable {
				active++
			}
		}
		appendLine(fmt.Sprintf("%s %d/%d", t.I18nBot("tgbot.inbounds"), active, len(inbounds)))
	}
	for _, report := range []struct {
		title string
		rows  []ClientThresholdRow
		err   error
	}{
		{"tgbot.backupLowQuota", quota, quotaErr},
		{"tgbot.backupLowValidity", validity, validityErr},
	} {
		label := t.I18nBot(report.title)
		if report.err != nil {
			logger.Warning("Telegram backup report:", report.err)
			appendLine("\n<b>" + label + "</b>")
			appendLine(t.I18nBot("tgbot.answers.errorOperation"))
			continue
		}
		appendLine(fmt.Sprintf("\n<b>%s (%d)</b>", label, len(report.rows)))
		if len(report.rows) == 0 {
			appendLine(t.I18nBot("tgbot.backupNoResults"))
		}
		for _, row := range report.rows {
			value := common.FormatTraffic(row.Remaining)
			if row.ExpiryTime > 0 {
				value = t.formatMessageTime(time.UnixMilli(row.ExpiryTime))
			}
			name := []rune(strings.Join(strings.Fields(row.Email), " "))
			if len(name) > 160 {
				name = append(name[:160], '…')
			}
			appendLine("• " + html.EscapeString(string(name)) + " — " + value)
		}
	}
	for _, line := range strings.Split(strings.TrimSpace(t.prepareServerUsageStats()), "\n") {
		line = strings.TrimSpace(line)
		if line != "" && len(line) < 950 {
			appendLine(line)
		}
	}
	return messages
}

func (t *Tgbot) telegramClientRenewalDetails(email string) string {
	account, err := (&AccountService{}).GetAccountByEmail(email)
	if err != nil || account == nil {
		// Legacy entries without a central account do not have renewal data.
		return ""
	}
	status := t.I18nBot("tgbot.renewalDisabled")
	if account.AutoRenew {
		status = t.I18nBot("tgbot.renewalEnabled")
	}
	lines := []string{
		"",
		t.I18nBot("tgbot.autoRenewStatus") + " " + status,
		fmt.Sprintf("%s %d", t.I18nBot("tgbot.autoRenewUsed"), account.AutoRenewCount),
	}
	if account.AutoRenewLimit > 0 {
		lines = append(lines,
			fmt.Sprintf("%s %d", t.I18nBot("tgbot.autoRenewRemaining"), max(0, account.AutoRenewLimit-account.AutoRenewCount)),
			fmt.Sprintf("%s %d", t.I18nBot("tgbot.autoRenewLimit"), account.AutoRenewLimit))
	} else {
		lines = append(lines, t.I18nBot("tgbot.autoRenewLimit")+" "+t.I18nBot("tgbot.unlimited"))
	}
	lines = append(lines, "", t.I18nBot("tgbot.reservationStatus"))
	if account.AutoRenewReservedAt <= 0 {
		lines = append(lines, t.I18nBot("tgbot.backupNoReservation"))
	} else {
		lines = append(lines, t.I18nBot("tgbot.reservationSaved"),
			t.I18nBot("tgbot.reservationDate")+" "+t.formatMessageTime(time.UnixMilli(account.AutoRenewReservedAt)))
		plan := AutoRenewPlan{Quota: account.AutoRenewQuota, Duration: account.AutoRenewDuration}
		if quota, duration, err := plan.PackageFor(account); err == nil {
			quotaLabel, durationLabel := t.I18nBot("tgbot.unlimited"), t.I18nBot("tgbot.unlimited")
			if quota > 0 {
				quotaLabel = common.FormatTraffic(quota)
			}
			if duration > 0 {
				durationLabel = (time.Duration(duration) * time.Millisecond).String()
			}
			lines = append(lines, t.I18nBot("tgbot.reservationDetails")+" "+quotaLabel+" / "+durationLabel)
		}
	}
	return strings.Join(append(lines, ""), "\n")
}
