package service

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mhsanaei/3x-ui/v2/config"
	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"github.com/mhsanaei/3x-ui/v2/logger"
	"github.com/mhsanaei/3x-ui/v2/xray"
	"github.com/oschwald/maxminddb-golang"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const clientActivityRetention = 30 * 24 * time.Hour
const clientActivityBatchLimit = 4096

// Owners can manage any account; a delegated grant applies to the operator's own customers.
func CanUseClientActivity(user *model.User) bool {
	return user != nil && user.Enable && (user.IsPanelOwner || (user.AllowClientActivity && user.Can(model.PermAccessInbounds)))
}

func clientActivityScope(db *gorm.DB, user *model.User) *gorm.DB {
	query := db.Table("accounts a")
	if user.IsPanelOwner {
		return query
	}
	return query.Where(database.ActivityOwnerSQL+" = ?", user.Id)
}

func ClientActivitySetting(user *model.User, email string) (*bool, error) {
	if !CanUseClientActivity(user) {
		return nil, nil
	}
	var row model.Account
	err := clientActivityScope(database.GetDB(), user).Select("a.id,a.activity_since").
		Where("LOWER(TRIM(a.email)) = ?", accountKey(email)).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	on := row.ActivitySince > 0
	return &on, nil
}

var refreshActivityAccounts = make(chan struct{}, 1)

func SetClientActivity(user *model.User, email string, enabled bool) error {
	if !CanUseClientActivity(user) {
		return gorm.ErrRecordNotFound
	}
	err := database.SnapshotTransaction(database.GetDB(), func(tx *gorm.DB) error {
		var row model.Account
		if err := clientActivityScope(tx, user).Select("a.id,a.activity_since").
			Where("LOWER(TRIM(a.email)) = ?", accountKey(email)).Take(&row).Error; err != nil {
			return err
		}
		if (row.ActivitySince > 0) == enabled {
			return nil
		}
		var since int64
		if enabled {
			since = time.Now().UnixNano()
		}
		return tx.Table("accounts").Where("id = ?", row.Id).UpdateColumn("activity_since", since).Error
	})
	if err == nil {
		requestClientActivityRefresh()
	}
	return err
}

func requestClientActivityRefresh() {
	select {
	case refreshActivityAccounts <- struct{}{}:
	default:
	}
}

type ClientActivityPurgeFilter struct {
	Details  bool
	Sessions bool
	From     int64
	Before   int64
}

func PurgeClientActivity(user *model.User, accountID int) error {
	return PurgeClientActivityFiltered(user, accountID, ClientActivityPurgeFilter{Details: true, Sessions: true})
}

// PurgeClientActivityFiltered deletes only the selected logs. The purge marker
// covers the same time range so buffered updates from older connections cannot
// recreate a deleted row. Other categories and dates keep receiving updates.
func PurgeClientActivityFiltered(user *model.User, accountID int, filter ClientActivityPurgeFilter) error {
	if !CanUseClientActivity(user) || accountID < 0 {
		return gorm.ErrRecordNotFound
	}
	if (!filter.Details && !filter.Sessions) || (filter.Before != 0 && filter.From >= filter.Before) {
		return errors.New("invalid activity purge filter")
	}
	return database.SnapshotTransaction(database.GetDB(), func(tx *gorm.DB) error {
		scope := clientActivityScope(tx, user).Select("a.id")
		if accountID > 0 {
			var account model.Account
			scope = scope.Where("a.id = ?", accountID)
			if err := scope.Session(&gorm.Session{}).Take(&account).Error; err != nil {
				return err
			}
		}
		deletedAt := time.Now().UnixMilli()
		purge := func(session bool, timestamp string, table any) error {
			read := tx.Where("account_id IN (?)", scope)
			if filter.Before != 0 {
				read = read.Where(timestamp+" >= ? AND "+timestamp+" < ?", filter.From, filter.Before)
			}
			if err := read.Delete(table).Error; err != nil {
				return err
			}
			// A later purge over the same dates supersedes older markers in this scope.
			older := tx.Where("account_id IN (?) AND session = ?", scope, session)
			if filter.Before != 0 {
				older = older.Where("before_time > 0 AND from_time >= ? AND before_time <= ?", filter.From, filter.Before)
			}
			if err := older.Delete(&model.ClientActivityPurge{}).Error; err != nil {
				return err
			}
			return tx.Exec(`INSERT INTO client_activity_purges(account_id,session,from_time,before_time,deleted_at)
				SELECT id,?,?,?,? FROM accounts WHERE id IN (?) AND activity_since > 0`,
				session, filter.From, filter.Before, deletedAt, scope).Error
		}
		if filter.Details {
			if err := purge(false, "bucket", &model.ClientConnectionActivity{}); err != nil {
				return err
			}
		}
		if filter.Sessions {
			return purge(true, "started_at", &model.ClientActivitySession{})
		}
		return nil
	})
}

type clientActivityEvent struct {
	Email        string
	Epoch        int64
	IP           string
	Domain       string
	Start        int64
	Elapsed      int64
	Completed    bool
	ConnectionID string
	Tag          string
	Protocol     string
	Seen         int64
	Upload       int64
	Download     int64
}

type monitoredClient struct {
	ID    int
	Email string
	Epoch int64
}

func monitoredClients(db *gorm.DB) ([]monitoredClient, error) {
	var clients []monitoredClient
	err := db.Model(&model.Account{}).Select("id,email,activity_since AS epoch").Where("activity_since > 0").Find(&clients).Error
	return clients, err
}

// StartClientActivity uses a private socket shared with the bundled core.
// It batches observations and rechecks the enrollment epoch in the write
// transaction, so buffered reports cannot repopulate activity after disabling.
func StartClientActivity(ctx context.Context) error {
	dir, err := os.MkdirTemp("", "vpnui-activity-")
	if err != nil {
		return err
	}
	listener, err := net.ListenUnixgram("unixgram", &net.UnixAddr{Name: filepath.Join(dir, "activity.sock"), Net: "unixgram"})
	if err != nil {
		os.RemoveAll(dir)
		return err
	}
	xray.SetClientActivityDir(dir)
	events := make(chan clientActivityEvent, clientActivityBatchLimit)
	go func() {
		buffer := make([]byte, 4096)
		for {
			n, _, err := listener.ReadFromUnix(buffer)
			if err != nil {
				return
			}
			var event clientActivityEvent
			if json.Unmarshal(buffer[:n], &event) == nil {
				select {
				case events <- event:
				default:
				}
			}
		}
	}()
	ready := make(chan struct{})
	go func() {
		defer os.RemoveAll(dir)
		defer listener.Close()
		defer xray.ClearClientActivityDir(dir)
		produceClientActivity(ctx, dir, events, ready)
	}()
	<-ready
	return nil
}

func produceClientActivity(ctx context.Context, dir string, events <-chan clientActivityEvent, ready chan<- struct{}) {
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	batch := make([]clientActivityEvent, 0, clientActivityBatchLimit)
	var published string
	publish := func() {
		rows, err := monitoredClients(database.GetDB())
		if err != nil {
			_ = os.Remove(filepath.Join(dir, "accounts.json"))
			published = ""
			return
		}
		accounts := make(map[string]int64, len(rows))
		for _, row := range rows {
			accounts[accountKey(row.Email)] = row.Epoch
		}
		data, err := json.Marshal(accounts)
		if err != nil || string(data) == published {
			return
		}
		temp := filepath.Join(dir, "accounts.tmp")
		if err := os.WriteFile(temp, data, 0600); err != nil {
			return
		}
		if err := os.Rename(temp, filepath.Join(dir, "accounts.json")); err == nil {
			published = string(data)
		}
	}
	publish()
	close(ready)
	var nextSweep time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case <-refreshActivityAccounts:
			publish()
		case event := <-events:
			if len(batch) < cap(batch) {
				batch = append(batch, event)
			}
		case now := <-tick.C:
			if len(batch) > 0 {
				if err := persistClientActivity(batch, now); err != nil {
					logger.Warning("client activity collection:", err)
				}
				batch = batch[:0]
			}
			publish()
			if now.After(nextSweep) {
				if err := pruneClientActivity(now); err != nil {
					logger.Warning("client activity retention:", err)
				}
				nextSweep = now.Add(time.Minute)
			}
		}
	}
}

func pruneClientActivity(now time.Time) error {
	cutoff := now.Add(-clientActivityRetention).UnixMilli()
	boundary := activityBucket(cutoff)
	return database.GetDB().Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("bucket < ? OR (bucket = ? AND last_seen < ?)", boundary, boundary, cutoff).
			Delete(&model.ClientConnectionActivity{}).Error; err != nil {
			return err
		}
		if err := tx.Where("started_at < ?", cutoff).Delete(&model.ClientActivitySession{}).Error; err != nil {
			return err
		}
		return tx.Where("deleted_at < ?", cutoff).Delete(&model.ClientActivityPurge{}).Error
	})
}

func activityBucket(t int64) int64 {
	const hour = int64(time.Hour / time.Millisecond)
	return t / hour * hour
}

func activityDomain(raw string) string {
	name := strings.TrimSuffix(strings.ToLower(raw), ".")
	if len(name) > 253 || !strings.Contains(name, ".") {
		return ""
	}
	if _, err := netip.ParseAddr(name); err == nil {
		return ""
	}
	for _, label := range strings.Split(name, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return ""
		}
		for _, ch := range label {
			if !((ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') || ch == '-') {
				return ""
			}
		}
	}
	return name
}

func persistClientActivity(events []clientActivityEvent, now time.Time) error {
	return database.SnapshotTransaction(database.GetDB(), func(tx *gorm.DB) error {
		clients, err := monitoredClients(tx)
		if err != nil {
			return err
		}
		byEmail := make(map[string]monitoredClient, len(clients))
		for _, client := range clients {
			byEmail[accountKey(client.Email)] = client
		}
		var purges []model.ClientActivityPurge
		cutoff := now.Add(-clientActivityRetention).UnixMilli()
		// A single read keeps the write batch consistent with a concurrent purge.
		// The range cutoff excludes markers for connections outside retention.
		if err := tx.Where("deleted_at >= ?", cutoff).Find(&purges).Error; err != nil {
			return err
		}
		byAccount := make(map[int][]model.ClientActivityPurge)
		for _, purge := range purges {
			byAccount[purge.AccountID] = append(byAccount[purge.AccountID], purge)
		}
		sessions := make(map[string]model.ClientActivitySession)
		type bucketKey struct {
			account    int
			ip, domain string
			bucket     int64
		}
		rows := make(map[bucketKey]model.ClientConnectionActivity, len(events))
		for _, event := range events {
			client := byEmail[event.Email]
			if client.ID == 0 || client.Epoch != event.Epoch || event.Start < cutoff || event.Start > now.UnixMilli()+5000 {
				continue
			}
			isSession := event.ConnectionID != ""
			if activityEventPurged(byAccount[client.ID], event.Start, isSession) {
				continue
			}
			ip, err := netip.ParseAddr(event.IP)
			if err != nil {
				continue
			}
			ip = ip.Unmap()
			if !ip.IsGlobalUnicast() || ip.Zone() != "" {
				continue
			}
			if isSession {
				if validSessionEvent(event, now.UnixMilli()) {
					row := sessions[event.ConnectionID]
					if row.ID == "" {
						row = model.ClientActivitySession{ID: event.ConnectionID, AccountID: client.ID, Epoch: client.Epoch, StartedAt: event.Start,
							Tag: event.Tag, Protocol: event.Protocol, IP: ip.String()}
					}
					row.LastSeen = max(row.LastSeen, min(event.Seen, now.UnixMilli()))
					row.Upload = max(row.Upload, event.Upload)
					row.Download = max(row.Download, event.Download)
					if event.Completed {
						row.EndedAt = max(row.EndedAt, min(event.Seen, now.UnixMilli()))
					}
					sessions[event.ConnectionID] = row
				}
				continue
			}
			domain := activityDomain(event.Domain)
			if event.Completed && (domain == "" || event.Elapsed < 0 || event.Elapsed > clientActivityRetention.Milliseconds()) {
				continue
			}
			key := bucketKey{client.ID, ip.String(), domain, activityBucket(event.Start)}
			row, exists := rows[key]
			if !exists {
				row = model.ClientConnectionActivity{AccountID: key.account, IP: key.ip, Domain: key.domain, Bucket: key.bucket, FirstSeen: event.Start}
			}
			row.FirstSeen = min(row.FirstSeen, event.Start)
			if event.Completed {
				row.Completed++
				row.ConnectionMillis += event.Elapsed
				row.LastSeen = max(row.LastSeen, min(event.Start+event.Elapsed, now.UnixMilli()))
			} else {
				row.Connections++
				row.LastSeen = max(row.LastSeen, event.Start)
			}
			rows[key] = row
		}
		if err := persistActivitySessions(tx, sessions); err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		batch := make([]model.ClientConnectionActivity, 0, len(rows))
		for _, row := range rows {
			batch = append(batch, row)
		}
		return tx.Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{
			"first_seen":        gorm.Expr("MIN(first_seen, excluded.first_seen)"),
			"last_seen":         gorm.Expr("MAX(last_seen, excluded.last_seen)"),
			"connections":       gorm.Expr("connections + excluded.connections"),
			"completed":         gorm.Expr("completed + excluded.completed"),
			"connection_millis": gorm.Expr("connection_millis + excluded.connection_millis"),
		})}).CreateInBatches(batch, 160).Error
	})
}

func activityEventPurged(purges []model.ClientActivityPurge, started int64, session bool) bool {
	for _, purge := range purges {
		if purge.Session == session && started <= purge.DeletedAt &&
			(purge.BeforeTime == 0 || (started >= purge.FromTime && started < purge.BeforeTime)) {
			return true
		}
	}
	return false
}

func validSessionEvent(event clientActivityEvent, now int64) bool {
	return len(event.ConnectionID) == 26 && len(event.Tag) <= 256 && len(event.Protocol) <= 64 &&
		event.Seen >= event.Start && event.Seen <= now+5000 && event.Upload >= 0 && event.Download >= 0
}

func persistActivitySessions(tx *gorm.DB, sessions map[string]model.ClientActivitySession) error {
	if len(sessions) == 0 {
		return nil
	}
	rows := make([]model.ClientActivitySession, 0, len(sessions))
	for _, row := range sessions {
		rows = append(rows, row)
	}
	return tx.Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{
		"last_seen": gorm.Expr("MAX(last_seen, excluded.last_seen)"),
		"ended_at":  gorm.Expr("MAX(ended_at, excluded.ended_at)"),
		"upload":    gorm.Expr("MAX(upload, excluded.upload)"),
		"download":  gorm.Expr("MAX(download, excluded.download)"),
	})}).CreateInBatches(rows, 160).Error
}

type ClientActivityListRow struct {
	ID       int    `json:"id"`
	Email    string `json:"email"`
	Comment  string `json:"comment"`
	Enabled  bool   `json:"enabled"`
	IPs      int    `json:"ips"`
	LastSeen int64  `json:"lastSeen"`
}

func ClientActivityList(user *model.User, before int, search string) ([]ClientActivityListRow, error) {
	rows := []ClientActivityListRow{}
	if !CanUseClientActivity(user) {
		return nil, gorm.ErrRecordNotFound
	}
	cutoff := time.Now().Add(-clientActivityRetention).UnixMilli()
	// Page the account rows before aggregating, keeping the query bounded on large panels.
	query := clientActivityScope(database.GetDB(), user).
		Select("a.id,a.email,a.comment,(a.activity_since>0) AS enabled").
		Where("(a.activity_since>0 OR EXISTS (SELECT 1 FROM client_connection_activities WHERE account_id=a.id AND last_seen>=?) OR EXISTS (SELECT 1 FROM client_activity_sessions WHERE account_id=a.id AND started_at>=?))", cutoff, cutoff)
	if before > 0 {
		query = query.Where("a.id < ?", before)
	}
	if search = strings.TrimSpace(search); search != "" {
		query = query.Where("(instr(LOWER(a.email),LOWER(?))>0 OR instr(LOWER(a.comment),LOWER(?))>0)", search, search)
	}
	if err := query.Order("a.id DESC").Limit(ActivityPageSize + 1).Scan(&rows).Error; err != nil || len(rows) == 0 {
		return rows, err
	}
	ids := make([]int, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	var totals []struct {
		AccountID, IPs int
		LastSeen       int64
	}
	if err := database.GetDB().Model(&model.ClientConnectionActivity{}).
		Select("account_id,COUNT(DISTINCT ip) AS ips,MAX(last_seen) AS last_seen").Where("account_id IN ? AND last_seen>=?", ids, cutoff).
		Group("account_id").Scan(&totals).Error; err != nil {
		return nil, err
	}
	byAccount := make(map[int]int, len(rows))
	for i := range rows {
		byAccount[rows[i].ID] = i
	}
	for _, total := range totals {
		row := &rows[byAccount[total.AccountID]]
		row.IPs, row.LastSeen = total.IPs, total.LastSeen
	}
	return rows, nil
}

type clientActivityIP struct {
	IP       string `json:"ip"`
	LastSeen int64  `json:"lastSeen"`
	Operator string `json:"operator"`
	Region   string `json:"region"`
	City     string `json:"city"`
}

type clientActivityDomain struct {
	Domain           string `json:"domain"`
	FirstSeen        int64  `json:"firstSeen"`
	LastSeen         int64  `json:"lastSeen"`
	Connections      int64  `json:"connections"`
	Completed        int64  `json:"completed"`
	ConnectionMillis int64  `json:"connectionMillis"`
}

type clientActivitySession struct {
	model.ClientActivitySession
	Online bool `json:"online" gorm:"-"`
}

type ClientActivityDetails struct {
	Sessions     []clientActivitySession `json:"sessions"`
	MoreSessions bool                    `json:"moreSessions"`
	IPs          []clientActivityIP      `json:"ips"`
	Domains      []clientActivityDomain  `json:"domains"`
	MoreIPs      bool                    `json:"moreIPs"`
	MoreSites    bool                    `json:"moreSites"`
}

func ClientActivityDetailsFor(ctx context.Context, user *model.User, id int, ipPage, sitePage, sessionPage int, language string) (ClientActivityDetails, error) {
	out := ClientActivityDetails{IPs: []clientActivityIP{}, Domains: []clientActivityDomain{}, Sessions: []clientActivitySession{}}
	if !CanUseClientActivity(user) || id < 1 {
		return out, gorm.ErrRecordNotFound
	}
	const pageSize = 25
	cutoff := time.Now().Add(-clientActivityRetention).UnixMilli()
	read := func() error {
		return database.GetDB().Transaction(func(tx *gorm.DB) error {
			var account model.Account
			if err := clientActivityScope(tx, user).Select("a.id,a.activity_since").Where("a.id = ?", id).Take(&account).Error; err != nil {
				return err
			}
			if err := tx.Model(&model.ClientActivitySession{}).Where("account_id = ? AND started_at >= ?", id, cutoff).
				Order("started_at DESC, id DESC").Offset(max(0, sessionPage-1) * pageSize).Limit(pageSize + 1).Find(&out.Sessions).Error; err != nil {
				return err
			}
			for i := range out.Sessions {
				row := &out.Sessions[i]
				row.Online = account.ActivitySince > 0 && row.Epoch == account.ActivitySince && row.EndedAt == 0 && row.LastSeen >= time.Now().Add(-50*time.Second).UnixMilli()
			}
			activity := tx.Model(&model.ClientConnectionActivity{}).Where("account_id = ? AND last_seen >= ?", id, cutoff)
			if err := activity.Session(&gorm.Session{}).Select("ip,MAX(last_seen) AS last_seen").
				Group("ip").Order("last_seen DESC, ip").Offset(max(0, ipPage-1) * pageSize).Limit(pageSize + 1).Scan(&out.IPs).Error; err != nil {
				return err
			}
			return activity.Where("domain <> ''").Select("domain,MIN(first_seen) AS first_seen,MAX(last_seen) AS last_seen," +
				"SUM(connections) AS connections,SUM(completed) AS completed,SUM(connection_millis) AS connection_millis").
				Group("domain").Order("last_seen DESC, domain").Offset(max(0, sitePage-1) * pageSize).Limit(pageSize + 1).Scan(&out.Domains).Error
		})
	}
	if err := read(); err != nil {
		return out, err
	}
	out.MoreSessions = len(out.Sessions) > pageSize
	out.Sessions = out.Sessions[:min(len(out.Sessions), pageSize)]
	out.MoreIPs = len(out.IPs) > pageSize
	out.MoreSites = len(out.Domains) > pageSize
	out.IPs = out.IPs[:min(len(out.IPs), pageSize)]
	out.Domains = out.Domains[:min(len(out.Domains), pageSize)]
	enrichClientActivityIPs(out.IPs, language)
	if len(out.IPs) != 0 && ClientActivityOnlineGeoEnabled() {
		fillOnlineActivityLocations(ctx, out.IPs, onlineActivityLocation)
	}
	return out, nil
}

func enrichClientActivityIPs(rows []clientActivityIP, language string) {
	if len(rows) == 0 {
		return
	}
	dir := config.GetBinFolderPath()
	city, _ := maxminddb.Open(filepath.Join(dir, "GeoLite2-City.mmdb"))
	if city != nil {
		defer city.Close()
	}
	asn, _ := maxminddb.Open(filepath.Join(dir, "GeoLite2-ASN.mmdb"))
	if asn != nil {
		defer asn.Close()
	}
	lang, _, _ := strings.Cut(language, "-")
	localName := func(names map[string]string) string {
		if names[lang] != "" {
			return names[lang]
		}
		return names["en"]
	}
	for i := range rows {
		row := &rows[i]
		ip := net.ParseIP(row.IP)
		if city != nil {
			type named struct {
				Names map[string]string `maxminddb:"names"`
			}
			var location struct {
				City         named   `maxminddb:"city"`
				Subdivisions []named `maxminddb:"subdivisions"`
			}
			if city.Lookup(ip, &location) == nil {
				row.City = localName(location.City.Names)
				if len(location.Subdivisions) > 0 {
					row.Region = localName(location.Subdivisions[0].Names)
				}
			}
		}
		if asn != nil {
			var network struct {
				Organization string `maxminddb:"autonomous_system_organization"`
			}
			if asn.Lookup(ip, &network) == nil {
				row.Operator = network.Organization
			}
		}
	}
}
