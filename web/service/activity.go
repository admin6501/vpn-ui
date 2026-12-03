package service

import (
	"strconv"
	"time"

	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"gorm.io/gorm"
)

const ActivityPageSize = 30

type ActivityService struct{}

func (ActivityService) RecordLogin(user *model.User, ip, os, kind string) error {
	return database.GetDB().Create(&model.PanelLoginEvent{
		UserID: user.Id, Username: user.Username, IP: ip, OS: os, Kind: kind, At: time.Now().UnixMilli(),
	}).Error
}

const (
	adminLoginLogging          = "activityAdminLoginLogging"
	representativeLoginLogging = "activityRepresentativeLoginLogging"
)

func legacyLoginHistoryDefaults() (admins, representatives bool, err error) {
	var settings []model.Setting
	err = database.GetDB().Where("key IN ?", []string{adminLoginLogging, representativeLoginLogging}).Find(&settings).Error
	admins, representatives = true, true
	for _, setting := range settings {
		if setting.Key == adminLoginLogging {
			admins = setting.Value != "false"
		} else {
			representatives = setting.Value != "false"
		}
	}
	return
}

type LoginHistoryAccount struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Enabled  bool   `json:"enabled"`
}

func (ActivityService) LoginHistoryAccounts() ([]LoginHistoryAccount, error) {
	var users []model.User
	if err := database.GetDB().Select("id, username, is_reseller, is_super_admin, admin_role_id, representative_role_id, login_history_visible").
		Where("NOT is_panel_owner").Order("LOWER(username), id").Find(&users).Error; err != nil {
		return nil, err
	}
	admins, representatives, err := legacyLoginHistoryDefaults()
	if err != nil {
		return nil, err
	}
	rows := make([]LoginHistoryAccount, 0, len(users))
	for _, user := range users {
		rows = append(rows, LoginHistoryAccount{user.Id, user.Username, showOwnLoginHistory(&user, admins, representatives)})
	}
	return rows, nil
}

func showOwnLoginHistory(user *model.User, admins, representatives bool) bool {
	if user.LoginHistoryVisible != nil {
		return *user.LoginHistoryVisible
	}
	if user.IsRepresentativeAccount() {
		return representatives
	}
	return admins
}

func (ActivityService) SetLoginHistoryVisible(id int, enabled bool) error {
	result := database.GetDB().Model(&model.User{}).Where("id = ? AND NOT is_panel_owner", id).
		UpdateColumn("login_history_visible", enabled)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (ActivityService) LoginEvents(user *model.User, own bool, before int64, filter ActivityHistoryFilter) ([]model.PanelLoginEvent, error) {
	if !user.IsPanelOwner {
		admins, representatives := true, true
		if user.LoginHistoryVisible == nil {
			var err error
			admins, representatives, err = legacyLoginHistoryDefaults()
			if err != nil {
				return nil, err
			}
		}
		if !showOwnLoginHistory(user, admins, representatives) {
			return nil, nil
		}
	}
	db := database.GetDB().Model(&model.PanelLoginEvent{})
	if !user.IsPanelOwner || own {
		db = db.Where("user_id = ?", user.Id)
	}
	if user.IsPanelOwner {
		db = filter.apply(db, "user_id")
	}
	var rows []model.PanelLoginEvent
	err := eventPage(db, before).Find(&rows).Error
	return rows, err
}

func eventPage(db *gorm.DB, before int64) *gorm.DB {
	if before > 0 {
		db = db.Where("id < ?", before)
	}
	return db.Order("id DESC").Limit(ActivityPageSize + 1)
}

func renewalEvents(user *model.User) *gorm.DB {
	db := database.GetDB().Model(&model.PanelClientEvent{}).Where("kind = ?", "autoRenewed")
	if !user.IsPanelOwner {
		db = db.Where("actor_id = ?", user.Id)
	}
	return db
}

func (ActivityService) RenewalEvents(user *model.User, before int64, filter ActivityHistoryFilter) ([]model.PanelClientEvent, error) {
	var rows []model.PanelClientEvent
	db := renewalEvents(user)
	if user.IsPanelOwner {
		db = filter.apply(db, "actor_id")
	}
	err := eventPage(db, before).Find(&rows).Error
	return rows, err
}

func (ActivityService) ChangeEvents(month time.Time, owner string, before int64, users ...*model.User) ([]model.PanelClientEvent, error) {
	db := scopeChangeEvents(monthEvents(month), users)
	if owner != "" {
		db = db.Where("owner = ?", owner)
	}
	return clientAuditEvents(db, before, ActivityPageSize+1)
}

func scopeChangeEvents(db *gorm.DB, users []*model.User) *gorm.DB {
	if len(users) == 0 || users[0].IsPanelOwner {
		return db
	}
	id := users[0].Id
	return db.Where(`(owner_id = ? OR actor_id = ?) AND NOT EXISTS (
		SELECT 1 FROM panel_client_hiddens h WHERE h.user_id=? AND h.event_id=panel_client_events.id)`, id, id, id)
}

func monthEvents(month time.Time) *gorm.DB {
	return database.GetDB().Model(&model.PanelClientEvent{}).Where("kind <> ? AND at >= ? AND at < ?",
		"autoRenewed", month.UnixMilli(), month.AddDate(0, 1, 0).UnixMilli())
}

func (ActivityService) ChangeMonths(users ...*model.User) ([]string, error) {
	months := []string{}
	db := database.GetDB().Model(&model.PanelClientEvent{}).Where("kind <> ?", "autoRenewed")
	err := scopeChangeEvents(db, users).
		Select("DISTINCT strftime('%Y-%m', at/1000, 'unixepoch') AS month").Order("month DESC").Scan(&months).Error
	return months, err
}

func (ActivityService) ChangeOwners(month time.Time) ([]string, error) {
	owners := []string{}
	err := monthEvents(month).Where("owner <> ''").Distinct("owner").Order("owner").Pluck("owner", &owners).Error
	return owners, err
}

func (ActivityService) HideClientChange(user *model.User, id int64) error {
	if user == nil || user.IsPanelOwner || id <= 0 {
		return gorm.ErrRecordNotFound
	}
	return database.GetDB().Exec(`INSERT OR IGNORE INTO panel_client_hiddens(user_id,event_id)
		SELECT ?, v.id FROM panel_client_events v JOIN panel_client_events target ON
			v.id=target.id OR (target.audit_operation<>'' AND v.audit_operation=target.audit_operation AND v.account_id=target.account_id)
		WHERE target.id=? AND (target.owner_id=? OR target.actor_id=?)
			AND (v.owner_id=? OR v.actor_id=?) AND v.kind<>'autoRenewed' AND target.kind<>'autoRenewed'`,
		user.Id, id, user.Id, user.Id, user.Id, user.Id).Error
}

type ClientChangeHiddenBy struct {
	EventID int64  `json:"-"`
	UserID  int    `json:"userId"`
	Name    string `json:"name"`
}

const sameClientChangeSQL = `(v.id=target.id OR (target.audit_operation<>'' AND v.audit_operation=target.audit_operation AND v.account_id=target.account_id))`

func (ActivityService) ClientChangeHiddenUsers(user *model.User, events []model.PanelClientEvent) (map[int64][]ClientChangeHiddenBy, error) {
	out := make(map[int64][]ClientChangeHiddenBy)
	if user == nil || !user.IsPanelOwner || len(events) == 0 {
		return out, nil
	}
	ids := make([]int64, 0, len(events))
	for _, event := range events {
		ids = append(ids, event.Id)
	}
	var rows []ClientChangeHiddenBy
	err := database.GetDB().Raw(`SELECT DISTINCT target.id AS event_id, h.user_id, u.username AS name
		FROM panel_client_events target JOIN panel_client_events v ON `+sameClientChangeSQL+`
		JOIN panel_client_hiddens h ON h.event_id=v.id JOIN users u ON u.id=h.user_id
		WHERE target.id IN ? AND v.kind<>'autoRenewed' ORDER BY u.username, h.user_id`, ids).Scan(&rows).Error
	for _, row := range rows {
		out[row.EventID] = append(out[row.EventID], row)
	}
	return out, err
}

func (ActivityService) RestoreClientChange(user *model.User, id int64, recipient int) error {
	if user == nil || !user.IsPanelOwner || id <= 0 || recipient <= 0 {
		return gorm.ErrRecordNotFound
	}
	result := database.GetDB().Exec(`DELETE FROM panel_client_hiddens WHERE user_id=? AND event_id IN (
		SELECT v.id FROM panel_client_events target JOIN panel_client_events v ON `+sameClientChangeSQL+`
		WHERE target.id=? AND target.kind<>'autoRenewed' AND v.kind<>'autoRenewed')`, recipient, id)
	if result.Error == nil && result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return result.Error
}

func (ActivityService) PurgeChangeEvents(month time.Time) error {
	return monthEvents(month).Delete(&model.PanelClientEvent{}).Error
}

func (ActivityService) ChangeRetention() (int, error) {
	setting, err := (&SettingService{}).getSetting(database.ClientActivityRetentionSetting)
	if database.IsNotFound(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	days, _ := strconv.Atoi(setting.Value)
	return days, nil
}

func (ActivityService) SetChangeRetention(days int) error {
	return (&SettingService{}).setInt(database.ClientActivityRetentionSetting, days)
}

func (ActivityService) PurgeExpiredClientChanges(now time.Time) error {
	// Check retention in the same statement as the delete so disabling it cannot
	// race a previously read setting. Account history is stored independently.
	return database.GetDB().Exec(`WITH retention AS (
		SELECT CAST(value AS INTEGER) AS days FROM settings WHERE key=? ORDER BY id LIMIT 1
	) DELETE FROM panel_client_events WHERE kind<>'autoRenewed' AND at < (
		SELECT ? - days * 86400000 FROM retention WHERE days BETWEEN 1 AND 3650
	)`, database.ClientActivityRetentionSetting, now.UnixMilli()).Error
}

func (ActivityService) ChangeLogging() (bool, error) {
	setting, err := (&SettingService{}).getSetting(database.ClientActivitySetting)
	if database.IsNotFound(err) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return setting.Value == "true", nil
}

func (ActivityService) SetChangeLogging(enabled bool) error {
	return (&SettingService{}).setBool(database.ClientActivitySetting, enabled)
}

// ScanExpired rotates the notice ID only when an account expires again or moves
// to another owner. An absent traffic row falls back to the account's expiry.
func (ActivityService) ScanExpired(now time.Time) error {
	const expired = `WITH expired AS (
		SELECT a.id account_id,` + database.ActivityOwnerSQL + ` owner_id, a.email
		FROM accounts a LEFT JOIN client_traffics t ON LOWER(TRIM(t.email))=LOWER(TRIM(a.email))
		WHERE (COALESCE(t.expiry_time,a.expiry_time)>0 AND COALESCE(t.expiry_time,a.expiry_time)<=?)
			OR (COALESCE(t.total,a.total_gb)>0 AND COALESCE(t.up,0)>=COALESCE(t.total,a.total_gb)-COALESCE(t.down,0))
	) `
	return database.SnapshotTransaction(database.GetDB(), func(tx *gorm.DB) error {
		var changed bool
		err := tx.Raw(expired+`SELECT EXISTS(
			SELECT 1 FROM expired e LEFT JOIN panel_expiries p ON p.account_id=e.account_id AND p.owner_id=e.owner_id
			WHERE e.owner_id>0 AND (p.id IS NULL OR p.email<>e.email)
			UNION ALL
			SELECT 1 FROM panel_expiries p LEFT JOIN expired e ON p.account_id=e.account_id AND p.owner_id=e.owner_id
			WHERE e.account_id IS NULL)`, now.UnixMilli()).Scan(&changed).Error
		if err != nil || !changed {
			return err
		}
		if err := tx.Exec(expired+`DELETE FROM panel_expiries WHERE NOT EXISTS
			(SELECT 1 FROM expired e WHERE e.account_id=panel_expiries.account_id AND e.owner_id=panel_expiries.owner_id)`, now.UnixMilli()).Error; err != nil {
			return err
		}
		return tx.Exec(expired+`INSERT INTO panel_expiries(account_id,owner_id,email)
			SELECT e.account_id,e.owner_id,e.email FROM expired e LEFT JOIN panel_expiries p ON p.account_id=e.account_id
			WHERE e.owner_id>0 AND (p.id IS NULL OR p.email<>e.email)
			ON CONFLICT(account_id) DO UPDATE SET email=excluded.email`, now.UnixMilli()).Error
	})
}

type ActivityNotice struct {
	Count   int64    `json:"count"`
	Through int64    `json:"through"`
	Names   []string `json:"names" gorm:"-"`
}

const noticeReadThroughSQL = "COALESCE((SELECT through FROM panel_activity_reads WHERE user_id=? AND kind=?),0)"

func activityReadKind(user *model.User, kind string) string {
	if kind == "expired" && user.IsPanelOwner {
		return "expiredAll"
	}
	return kind
}

func noticeEvents(user *model.User, kind string) *gorm.DB {
	switch kind {
	case "renewals":
		return renewalEvents(user)
	case "changes":
		return database.GetDB().Model(&model.PanelClientEvent{}).
			Where("kind <> 'autoRenewed' AND (actor_id>0 OR audit_operation<>'') AND ?", user.IsPanelOwner)
	case "payments":
		return database.GetDB().Table("(?) AS payment_notices",
			pendingPayments(user).Select("p.revision AS id, a.email").
				Where("?", user.Can(model.PermAccessInbounds) && user.PaymentReminders))
	default:
		query := database.GetDB().Model(&model.PanelExpiry{})
		if !user.IsPanelOwner {
			query = query.Where("owner_id = ?", user.Id)
		}
		return query
	}
}

func (ActivityService) Notifications(user *model.User, kind string) (ActivityNotice, error) {
	result := ActivityNotice{Names: []string{}}
	if kind == "renewals" && user.RenewalNoticesDisabled ||
		kind == "changes" && !user.IsPanelOwner ||
		kind == "payments" && (!user.PaymentReminders || !user.Can(model.PermAccessInbounds)) {
		return result, nil
	}
	db := noticeEvents(user, kind).Where("id > "+noticeReadThroughSQL, user.Id, activityReadKind(user, kind))
	count := "COUNT(*)"
	if kind == "changes" {
		count = "COUNT(DISTINCT " + clientAuditKeySQL + ")"
		// A request can write another detail after its first audit row was seen.
		db = db.Where(`(audit_operation='' OR NOT EXISTS (
			SELECT 1 FROM panel_client_events seen WHERE seen.audit_operation<>'' AND
			seen.audit_operation=panel_client_events.audit_operation AND seen.account_id=panel_client_events.account_id
			AND seen.id<=`+noticeReadThroughSQL+`))`, user.Id, kind)
	}
	err := db.Session(&gorm.Session{}).Select(count + " AS count, COALESCE(MAX(id),0) AS through").Scan(&result).Error
	if err != nil || result.Count == 0 {
		return result, err
	}
	query := db.Where("id <= ?", result.Through).Limit(8)
	if kind == "changes" {
		query = query.Group("email").Order("MAX(id) DESC")
	} else {
		query = query.Order("id DESC")
	}
	err = query.Pluck("email", &result.Names).Error
	return result, err
}

func (ActivityService) SetRenewalNotices(user *model.User, enabled bool) error {
	return database.GetDB().Model(&model.User{}).Where("id = ?", user.Id).
		UpdateColumn("renewal_notices_disabled", !enabled).Error
}

func (ActivityService) DismissNotice(user *model.User, kind string, through int64) error {
	var valid int64
	err := noticeEvents(user, kind).Where("id <= ?", through).Select("COALESCE(MAX(id),0)").Scan(&valid).Error
	if err != nil || valid == 0 {
		return err
	}
	return database.GetDB().Exec(`INSERT INTO panel_activity_reads(user_id,kind,through) VALUES(?,?,?)
		ON CONFLICT(user_id,kind) DO UPDATE SET through=MAX(panel_activity_reads.through,excluded.through)`,
		user.Id, activityReadKind(user, kind), valid).Error
}
