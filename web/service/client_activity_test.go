package service

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"gorm.io/gorm"
)

func TestClientConnectionActivityOptInAndScope(t *testing.T) {
	newAccountsDB(t)
	db := database.GetDB()
	owner := &model.User{Id: 1, Enable: true, IsPanelOwner: true}
	operator := &model.User{Id: 20, Enable: true, AllowClientActivity: true, Permissions: model.PermAccessInbounds}
	other := &model.User{Id: 21, Enable: true, AllowClientActivity: true, Permissions: model.PermAccessInbounds}
	otherwisePrivileged := &model.User{Id: 22, Enable: true, IsSuperAdmin: true}
	account := model.Account{Email: "monitor@example.test", OwnerAdminID: operator.Id, OwnerConfirmed: true, Enable: true}
	if err := db.Create(&account).Error; err != nil {
		t.Fatal(err)
	}
	for _, user := range []*model.User{other, otherwisePrivileged} {
		if err := SetClientActivity(user, account.Email, true); !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Fatalf("caller %d activated another client: %v", user.Id, err)
		}
	}
	now := time.Now()
	start := now.Add(-time.Minute).UnixMilli()
	begin := clientActivityEvent{Email: account.Email, IP: "2001:4860::1", Domain: "Example.com.", Start: start}
	if err := persistClientActivity([]clientActivityEvent{begin}, now); err != nil {
		t.Fatal(err)
	}
	if list, err := ClientActivityList(owner, 0, ""); err != nil || len(list) != 0 {
		t.Fatalf("recorded an unmonitored client: %v %v", list, err)
	}
	if err := SetClientActivity(operator, account.Email, true); err != nil {
		t.Fatal(err)
	}
	if value, err := ClientActivitySetting(operator, account.Email); err != nil || value == nil || !*value {
		t.Fatalf("missing saved preference: %v %v", value, err)
	}
	var saved model.Account
	if err := db.First(&saved, account.Id).Error; err != nil || saved.ActivitySince == 0 {
		t.Fatalf("missing enrollment epoch: %v", err)
	}
	begin.Epoch = saved.ActivitySince
	closed := begin
	closed.Completed, closed.Elapsed = true, 2500
	secondIP := begin
	secondIP.IP, secondIP.Domain = "1.1.1.1", "https://example.com/hidden"
	external := begin
	external.Epoch++
	external.IP = "8.8.8.8"
	if err := persistClientActivity([]clientActivityEvent{begin, closed, secondIP, external}, now); err != nil {
		t.Fatal(err)
	}
	if err := persistClientActivity([]clientActivityEvent{begin, closed}, now); err != nil {
		t.Fatal(err)
	}
	for _, user := range []*model.User{owner, operator} {
		list, err := ClientActivityList(user, 0, "monitor")
		if err != nil || len(list) != 1 || list[0].IPs != 2 || !list[0].Enabled {
			t.Fatalf("unexpected list: %v %v", list, err)
		}
		detail, err := ClientActivityDetailsFor(context.Background(), user, account.Id, 1, 1, 1, "fa-IR")
		if err != nil || len(detail.IPs) != 2 || len(detail.Domains) != 1 {
			t.Fatalf("unexpected detail: %+v %v", detail, err)
		}
		domain := detail.Domains[0]
		if domain.Domain != "example.com" || domain.Connections != 2 || domain.FirstSeen != begin.Start || domain.LastSeen != min(begin.Start+closed.Elapsed, now.UnixMilli()) {
			t.Fatalf("wrong domain summary: %+v", domain)
		}
	}
	if _, err := ClientActivityDetailsFor(context.Background(), other, account.Id, 1, 1, 1, "en-US"); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("other operator accessed private activity: %v", err)
	}
	if list, err := ClientActivityList(other, 0, ""); err != nil || len(list) != 0 {
		t.Fatalf("other operator received activity: %v %v", list, err)
	}
	if err := SetClientActivity(owner, account.Email, false); err != nil {
		t.Fatal(err)
	}
	if err := SetClientActivity(owner, account.Email, true); err != nil {
		t.Fatal(err)
	}
	closed.Elapsed += 5000
	if err := persistClientActivity([]clientActivityEvent{closed}, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	detail, err := ClientActivityDetailsFor(context.Background(), owner, account.Id, 1, 1, 1, "en-US")
	if err != nil || len(detail.Domains) != 1 || detail.Domains[0].LastSeen != min(begin.Start+2500, now.UnixMilli()) {
		t.Fatalf("queued event persisted after permission changed: %+v %v", detail, err)
	}
	if err := db.Delete(&account).Error; err != nil {
		t.Fatal(err)
	}
	var count int64
	if err := db.Model(&model.ClientConnectionActivity{}).Count(&count).Error; err != nil || count != 0 {
		t.Fatalf("deleted account left activity: %d %v", count, err)
	}
}

func TestClientActivityPurgeDeletesOnlyAuthorizedLogs(t *testing.T) {
	newAccountsDB(t)
	db := database.GetDB()
	owner := &model.User{Id: 1, Enable: true, IsPanelOwner: true}
	operator := &model.User{Id: 20, Enable: true, AllowClientActivity: true, Permissions: model.PermAccessInbounds}
	accounts := []model.Account{
		{Email: "first@example.test", OwnerAdminID: operator.Id, OwnerConfirmed: true, Enable: true},
		{Email: "second@example.test", OwnerAdminID: operator.Id, OwnerConfirmed: true, Enable: true},
		{Email: "outside@example.test", OwnerAdminID: 21, OwnerConfirmed: true, Enable: true},
	}
	if err := db.Create(&accounts).Error; err != nil {
		t.Fatal(err)
	}
	for i := range accounts {
		if err := SetClientActivity(owner, accounts[i].Email, true); err != nil {
			t.Fatal(err)
		}
		if err := db.First(&accounts[i], accounts[i].Id).Error; err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	var events []clientActivityEvent
	for _, account := range accounts {
		events = append(events, clientActivityEvent{
			Email: account.Email, Epoch: account.ActivitySince, IP: "1.1.1.1", Domain: "example.com", Start: now.UnixMilli(),
		})
	}
	if err := persistClientActivity(events, now); err != nil {
		t.Fatal(err)
	}
	if err := PurgeClientActivity(operator, accounts[2].Id); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("delegated purge reached another account: %v", err)
	}
	if err := PurgeClientActivity(operator, accounts[0].Id); err != nil {
		t.Fatal(err)
	}
	if rows, err := ClientActivityList(operator, 0, "first@"); err != nil || len(rows) != 0 {
		t.Fatalf("fully purged client remained listed: %+v %v", rows, err)
	}
	fresh := events[0]
	future := time.Now().Add(time.Second)
	fresh.Start = future.UnixMilli()
	if err := persistClientActivity([]clientActivityEvent{fresh}, future); err != nil {
		t.Fatal(err)
	}
	if rows, err := ClientActivityList(operator, 0, "first@"); err != nil || len(rows) != 1 || !rows[0].Enabled {
		t.Fatalf("fresh logs did not restore the collecting client: %+v %v", rows, err)
	}
	if err := PurgeClientActivity(operator, accounts[0].Id); err != nil {
		t.Fatal(err)
	}

	checkIDs := func(want ...int) {
		t.Helper()
		var ids []int
		if err := db.Model(&model.ClientConnectionActivity{}).Distinct("account_id").Order("account_id").Pluck("account_id", &ids).Error; err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(ids, want) {
			t.Fatalf("activity accounts %v, want %v", ids, want)
		}
	}
	checkIDs(accounts[1].Id, accounts[2].Id)
	if err := PurgeClientActivity(operator, 0); err != nil {
		t.Fatal(err)
	}
	checkIDs(accounts[2].Id)
	if err := PurgeClientActivity(owner, 0); err != nil {
		t.Fatal(err)
	}
	if err := persistClientActivity(events, now); err != nil {
		t.Fatal(err)
	}
	checkIDs()
	for _, account := range accounts {
		value, err := ClientActivitySetting(owner, account.Email)
		if err != nil || value == nil || !*value {
			t.Fatalf("purge changed the recording setting for %s: %v", account.Email, err)
		}
	}
}

func TestClientActivitySessionCountersRangePurgeAndRetention(t *testing.T) {
	newAccountsDB(t)
	db := database.GetDB()
	owner := &model.User{Id: 1, Enable: true, IsPanelOwner: true}
	account := model.Account{Email: "connection@example.test", Enable: true}
	if err := db.Create(&account).Error; err != nil {
		t.Fatal(err)
	}
	if err := SetClientActivity(owner, account.Email, true); err != nil {
		t.Fatal(err)
	}
	if err := db.First(&account, account.Id).Error; err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	start := now.AddDate(0, 0, -2).Truncate(24 * time.Hour).Add(6 * time.Hour)
	secondStart := start.AddDate(0, 0, 1)
	first := clientActivityEvent{
		Email: account.Email, Epoch: account.ActivitySince, IP: "1.1.1.1",
		ConnectionID: "AAAAAAAAAAAAAAAAAAAAAAAAAA", Protocol: "vless", Tag: "VLESS-A",
		Start: start.UnixMilli(), Seen: start.Add(3 * time.Minute).UnixMilli(),
		Upload: 4096, Download: 16384, Completed: true,
	}
	stale := first
	stale.Completed, stale.Upload, stale.Download = false, 20, 10
	stale.Seen = start.Add(time.Minute).UnixMilli()
	second := first
	second.ConnectionID = "BBBBBBBBBBBBBBBBBBBBBBBBBB"
	second.Start, second.Seen = secondStart.UnixMilli(), secondStart.Add(time.Minute).UnixMilli()
	details := clientActivityEvent{Email: account.Email, Epoch: account.ActivitySince, IP: "1.1.1.1", Domain: "example.com", Start: start.UnixMilli()}
	if err := persistClientActivity([]clientActivityEvent{first, details, second}, now); err != nil {
		t.Fatal(err)
	}
	if err := persistClientActivity([]clientActivityEvent{stale}, now); err != nil {
		t.Fatal(err)
	}

	read := func() ClientActivityDetails {
		t.Helper()
		result, err := ClientActivityDetailsFor(context.Background(), owner, account.Id, 1, 1, 1, "en-US")
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	initial := read()
	if len(initial.Sessions) != 2 || initial.Sessions[1].Tag != "VLESS-A" || initial.Sessions[1].EndedAt != first.Seen ||
		initial.Sessions[1].Upload != first.Upload || initial.Sessions[1].Download != first.Download ||
		len(initial.Domains) != 1 {
		t.Fatalf("unexpected connection data: %+v", initial)
	}
	day := start.Truncate(24 * time.Hour)
	if err := PurgeClientActivityFiltered(owner, account.Id, ClientActivityPurgeFilter{
		Sessions: true, From: day.UnixMilli(), Before: day.AddDate(0, 0, 1).UnixMilli(),
	}); err != nil {
		t.Fatal(err)
	}
	if err := persistClientActivity([]clientActivityEvent{first, second}, now); err != nil {
		t.Fatal(err)
	}
	filtered := read()
	if len(filtered.Sessions) != 1 || filtered.Sessions[0].ID != second.ConnectionID || len(filtered.Domains) != 1 {
		t.Fatalf("filtered purge crossed its dates or log types: %+v", filtered)
	}
	if err := PurgeClientActivityFiltered(owner, account.Id, ClientActivityPurgeFilter{Details: true}); err != nil {
		t.Fatal(err)
	}
	if err := persistClientActivity([]clientActivityEvent{details}, now); err != nil {
		t.Fatal(err)
	}
	filtered = read()
	if len(filtered.Sessions) != 1 || len(filtered.Domains) != 0 {
		t.Fatalf("details-only purge removed sessions or resurrected details: %+v", filtered)
	}

	old := now.Add(-31 * 24 * time.Hour).UnixMilli()
	recent := now.Add(-29 * 24 * time.Hour).UnixMilli()
	for _, at := range []int64{old, recent} {
		if err := db.Create(&model.ClientConnectionActivity{
			AccountID: account.Id, IP: "1.1.1.1", Bucket: activityBucket(at), LastSeen: at, FirstSeen: at,
		}).Error; err != nil {
			t.Fatal(err)
		}
	}
	expiredSession := model.ClientActivitySession{ID: first.ConnectionID, AccountID: account.Id, StartedAt: old, LastSeen: old}
	if err := db.Create(&expiredSession).Error; err != nil {
		t.Fatal(err)
	}
	if err := pruneClientActivity(now); err != nil {
		t.Fatal(err)
	}
	var retained []model.ClientConnectionActivity
	if err := db.Find(&retained).Error; err != nil || len(retained) != 1 || retained[0].FirstSeen != recent {
		t.Fatalf("30-day detail retention: %+v %v", retained, err)
	}
	var num int64
	if err := db.Model(&model.ClientActivitySession{}).Count(&num).Error; err != nil || num != 1 {
		t.Fatalf("30-day session retention: %d %v", num, err)
	}
}

func TestClientActivityOnlineWindowsGroupFlowsByIP(t *testing.T) {
	newAccountsDB(t)
	db := database.GetDB()
	now := time.Now().UnixMilli()
	const epoch = 1
	flows := []model.ClientActivitySession{
		{ID: "older", AccountID: 1, Epoch: epoch, Protocol: "vless", IP: "192.0.2.1", StartedAt: now - 240000, LastSeen: now - 230000, EndedAt: now - 230000, Upload: 99},
		{ID: "first", AccountID: 1, Epoch: epoch, Protocol: "vless", IP: "192.0.2.1", StartedAt: now - 160000, LastSeen: now - 20000, EndedAt: now - 20000, Upload: 7},
		{ID: "second", AccountID: 1, Epoch: epoch, Protocol: "vless", IP: "192.0.2.1", StartedAt: now - 110000, LastSeen: now - 80000, Upload: 11, Download: 17},
		{ID: "third", AccountID: 1, Epoch: epoch, Protocol: "vless", IP: "192.0.2.1", StartedAt: now - 8000, LastSeen: now - 2000, EndedAt: now - 2000, Upload: 13, Download: 19},
		{ID: "other-device", AccountID: 1, Epoch: epoch, Protocol: "vless", IP: "192.0.2.2", StartedAt: now - 3000, LastSeen: now - 1000, Upload: 29},
	}
	if err := db.Create(&flows).Error; err != nil {
		t.Fatal(err)
	}
	var windows []clientActivitySession
	if err := readClientOnlineWindows(db, 1, epoch, now-300000, now, 2, 0, &windows); err != nil {
		t.Fatal(err)
	}
	if len(windows) != 3 || !windows[0].Online || windows[0].IP != "192.0.2.2" || windows[0].Upload != 29 ||
		!windows[1].Online || windows[1].Upload != 31 || windows[1].Download != 36 || windows[1].EndedAt != 0 ||
		windows[2].Online || windows[2].Upload != 99 || windows[2].EndedAt != now-230000 {
		t.Fatalf("unexpected online windows: %+v", windows)
	}
	windows = nil
	if err := readClientOnlineWindows(db, 1, epoch, now-300000, now+60000, 2, 0, &windows); err != nil {
		t.Fatal(err)
	}
	if len(windows) != 3 || windows[1].Online || !windows[1].Observed || windows[1].EndedAt != now-2000 {
		t.Fatalf("idle window should end at the last observation: %+v", windows)
	}
}

func TestClientActivityOnlineWindowsPreserveNativeDisconnects(t *testing.T) {
	newAccountsDB(t)
	db := database.GetDB()
	now := time.Now().UnixMilli()
	flows := []model.ClientActivitySession{
		{ID: "ssh-before", AccountID: 1, Epoch: 1, Protocol: "ssh", IP: "192.0.2.1",
			StartedAt: now - 20000, LastSeen: now - 10000, EndedAt: now - 10000},
		{ID: "ssh-after", AccountID: 1, Epoch: 1, Protocol: "ssh", IP: "192.0.2.1",
			StartedAt: now - 5000, LastSeen: now - 1000, EndedAt: now - 1000},
	}
	if err := db.Create(&flows).Error; err != nil {
		t.Fatal(err)
	}
	var windows []clientActivitySession
	if err := readClientOnlineWindows(db, 1, 1, now-60000, now, 25, 0, &windows); err != nil {
		t.Fatal(err)
	}
	if len(windows) != 2 || windows[0].Online || windows[1].Online ||
		windows[0].EndedAt != flows[1].EndedAt || windows[1].EndedAt != flows[0].EndedAt {
		t.Fatalf("explicit disconnects should immediately close distinct sessions: %+v", windows)
	}
}

func TestClientActivitySeparatesInboundsAndListsLiveIPs(t *testing.T) {
	newAccountsDB(t)
	db := database.GetDB()
	now := time.Now().UnixMilli()
	current := model.ClientActivitySession{ID: "hysteria", AccountID: 1, Epoch: 1,
		Tag: "edge-hysteria", Protocol: "hysteria", IP: "192.0.2.1",
		StartedAt: now - 10000, LastSeen: now - 1000, Download: 10}
	otherInbound := current
	otherInbound.ID, otherInbound.Tag, otherInbound.Protocol, otherInbound.Download = "vless", "edge-vless", "vless", 20
	otherIP := otherInbound
	otherIP.ID, otherIP.IP, otherIP.Download = "other", "192.0.2.2", 30
	disconnected := otherInbound
	disconnected.ID, disconnected.IP, disconnected.LastSeen, disconnected.EndedAt, disconnected.StartedAt =
		"old", "192.0.2.3", now-70000, now-70000, now-80000
	if err := db.Create(&[]model.ClientActivitySession{current, otherInbound, otherIP, disconnected}).Error; err != nil {
		t.Fatal(err)
	}
	var windows []clientActivitySession
	if err := readClientOnlineWindows(db, 1, 1, now-100000, now, 25, 0, &windows); err != nil {
		t.Fatal(err)
	}
	if len(windows) != 4 {
		t.Fatalf("want independent rows for each IP and inbound: %+v", windows)
	}
	for _, window := range windows {
		if window.Tag == "" || window.Online != (window.ID != "old") {
			t.Fatalf("wrong inbound or online state: %+v", window)
		}
	}
	var live []string
	if err := readClientActivityOnlineIPs(db, 1, 1, &live); err != nil {
		t.Fatal(err)
	}
	if len(live) != 2 || !(live[0] == "192.0.2.1" && live[1] == "192.0.2.2" || live[1] == "192.0.2.1" && live[0] == "192.0.2.2") {
		t.Fatalf("want only the two currently connected IPs, got %v", live)
	}
}
