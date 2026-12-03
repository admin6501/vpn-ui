package service

import (
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mhsanaei/3x-ui/v2/config"
	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"github.com/mhsanaei/3x-ui/v2/xray"
)

func BenchmarkClientAccountRateSampling(b *testing.B) {
	for _, size := range []int{100, 1000, 10000} {
		b.Run(strconv.Itoa(size), func(b *testing.B) {
			records := make([]*xray.ClientTraffic, size)
			for i := range records {
				records[i] = &xray.ClientTraffic{Email: "test-" + strconv.Itoa(i), Up: 1234, Down: 5678}
			}
			b.ReportAllocs()
			for b.Loop() {
				ObserveLocalAccountRates(records, time.Now(), 10*time.Second)
				CurrentAccountRates()
			}
			ObserveLocalAccountRates(nil, time.Now(), 10*time.Second)
		})
	}
}

func TestAccountAutoRenewAndHistory(t *testing.T) {
	for _, tc := range []struct {
		name                    string
		total, expiry           int64
		optIn, enabled, renewed bool
	}{
		{"depleted quota", 10 * gb, 0, true, true, true},
		{"expired without quota", 0, time.Now().Add(-time.Hour).UnixMilli(), true, true, true},
		{"manual disable", 10 * gb, 0, true, false, false},
		{"default off", 10 * gb, 0, false, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := newAccountsDB(t)
			a := renewFixture(t, svc, tc.total, tc.expiry, 7*dayMillis, tc.enabled)
			if tc.optIn {
				if err := svc.SetAutoRenew(a.Email, true); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := svc.RenewDueAccounts(); err != nil {
				t.Fatal(err)
			}
			got, err := svc.GetAccountByEmail(a.Email)
			if err != nil {
				t.Fatal(err)
			}
			if (got.LastRenewedAt > 0) != tc.renewed {
				t.Fatalf("unexpected renewal: %+v", got)
			}
			if got.CreatedAt != a.CreatedAt || got.SubID != a.SubID || got.TotalGB != tc.total {
				t.Fatal("renewal discarded package identity")
			}
			traffic := accountTrafficOf(t, a.Email)
			if tc.renewed && (traffic.Up != 0 || traffic.Down != 0 || !traffic.Enable || traffic.AllTime != 15*gb) {
				t.Fatalf("unexpected traffic state: %+v", traffic)
			}
			if !tc.renewed && traffic.Up+traffic.Down != 10*gb {
				t.Fatal("ineligible client's traffic changed")
			}
			if _, err := svc.RenewDueAccounts(); err != nil {
				t.Fatal(err)
			}
			again, err := svc.GetAccountByEmail(a.Email)
			if err != nil || again.LastRenewedAt != got.LastRenewedAt {
				t.Fatal("same depletion renewed twice")
			}

			if _, err := svc.AccountHistory(&model.User{Id: 2}, a.Email, 0); err == nil {
				t.Fatal("unassigned account's history was exposed")
			}
			history, err := svc.AccountHistory(&model.User{IsSuperAdmin: true}, a.Email, 0)
			if err != nil || len(history.Events) == 0 {
				t.Fatalf("missing history: %+v, %v", history, err)
			}
			if tc.renewed && history.Events[0].Kind != "autoRenewed" {
				t.Fatal(history.Events)
			}
			if history.Events[len(history.Events)-1].Kind != "created" {
				t.Fatal(history.Events)
			}
			for _, event := range history.Events {
				if strings.Contains(event.Changes, a.Password) {
					t.Fatal("credentials leaked in audit history")
				}
			}
		})
	}
}

func TestClientAccountOnlineSortAndRates(t *testing.T) {
	rows := []AccountRow{
		{Id: 1, Email: "z", OnlineSince: 100},
		{Id: 2, Email: "a", OnlineSince: 200},
		{Id: 3, Email: "b", LastOnline: 50},
		{Id: 4, Email: "x", LastOnline: 90},
	}
	live := map[string]bool{"z": true, "a": true}
	sortAccountRows(rows, nil, live, AccountSortOnline)
	if !equal(names(rows), []string{"z", "a", "x", "b"}) {
		t.Fatal(names(rows))
	}
	sortAccountRows(rows, nil, live, AccountSortOffline)
	if !equal(names(rows), []string{"b", "x", "a", "z"}) {
		t.Fatal(names(rows))
	}
	var tracker onlineStarts
	tracker.observe([]string{"Alpha"}, 100)
	tracker.observe([]string{"alpha", "Beta"}, 200)
	if got := tracker.snapshot(); got["alpha"] != 100 || got["beta"] != 200 {
		t.Fatal(got)
	}
	tracker.observe([]string{"beta"}, 300)
	tracker.observe([]string{"alpha", "beta"}, 400)
	if got := tracker.snapshot(); got["alpha"] != 400 {
		t.Fatal(got)
	}

	now := time.Now()
	ObserveLocalAccountRates([]*xray.ClientTraffic{{Email: "Rate-Test", Up: 1000, Down: 2000}, {Email: "rate-test", Up: 2000}}, now, 10*time.Second)
	defer ObserveLocalAccountRates(nil, time.Now(), 10*time.Second)
	got := CurrentAccountRates()["rate-test"]
	if got.Up != 300 || got.Down != 200 {
		t.Fatal(got)
	}
}

func TestAccountAutoRenewDoesNotBypassManualBilling(t *testing.T) {
	svc := newAccountsDB(t)
	a := renewFixture(t, svc, 10*gb, 0, 0, true)
	owner := &model.User{Username: "auto-renew-reseller", Password: "unused", Enable: true, IsReseller: true}
	db := database.GetDB()
	if err := db.Create(owner).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.ResellerClient{Email: a.Email, UserId: owner.Id, ChargedBytes: 10 * gb}).Error; err != nil {
		t.Fatal(err)
	}
	if err := svc.SetAutoRenew(a.Email, true); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RenewDueAccounts(); err != nil {
		t.Fatal(err)
	}
	got, err := svc.GetAccountByEmail(a.Email)
	if err != nil || got.LastRenewedAt != 0 || accountTrafficOf(t, a.Email).Up != 4*gb {
		t.Fatalf("unfunded renewal modified state: %+v, %v", got, err)
	}
}

func TestAutomaticRenewalLimitCountsQuotaAndTimeOnce(t *testing.T) {
	accounts := newAccountsDB(t)
	db := database.GetDB()
	account := renewFixture(t, accounts, 10*gb, time.Now().Add(time.Hour).UnixMilli(), dayMillis, true)
	limit := 2
	if err := accounts.ConfigureAutoRenew(account.Email, true, &limit); err != nil {
		t.Fatal(err)
	}
	traffic := db.Model(&xray.ClientTraffic{}).Where("email=?", account.Email)
	for i, depleted := range []map[string]any{
		{"up": 10 * gb, "down": 0},
		{"expiry_time": 1},
		{"expiry_time": 1, "up": 10 * gb},
	} {
		if err := traffic.Updates(depleted).Error; err != nil {
			t.Fatal(err)
		}
		if _, err := accounts.RenewDueAccounts(); err != nil {
			t.Fatal(err)
		}
		var current model.Account
		if err := db.First(&current, account.Id).Error; err != nil {
			t.Fatal(err)
		}
		if current.AutoRenewCount != min(i+1, 2) {
			t.Fatalf("renewal round %d used %d renewals", i, current.AutoRenewCount)
		}
		if current.AutoRenew != (i == 0) {
			t.Fatalf("unexpected automatic renewal switch in round %d: %v", i, current.AutoRenew)
		}
		var stored xray.ClientTraffic
		if err := db.Where("email=?", account.Email).First(&stored).Error; err != nil {
			t.Fatal(err)
		}
		if renewalDepleted(&stored, time.Now().UnixMilli()) != (i == 2) {
			t.Fatalf("unexpected depletion after round %d: %+v", i, stored)
		}
	}
	limit = 1
	if err := accounts.ConfigureAutoRenew(account.Email, true, &limit); err != nil {
		t.Fatal(err)
	}
	if current, err := accounts.GetAccountByEmail(account.Email); err != nil || current.AutoRenew || current.AutoRenewCount != 2 {
		t.Fatalf("editing the limit must not reset successful renewals: %+v, %v", current, err)
	}
	for i := 0; i < 2; i++ {
		if err := accounts.ConfigureAutoRenewPlan(account.Email, true, &limit, &AutoRenewPlan{ResetCount: true}); err != nil {
			t.Fatal(err)
		}
		current, err := accounts.GetAccountByEmail(account.Email)
		if err != nil || !current.AutoRenew || current.AutoRenewCount != 0 {
			t.Fatalf("rearming automatic renewal: %+v, %v", current, err)
		}
		if err := traffic.Update("expiry_time", 1).Error; err != nil {
			t.Fatal(err)
		}
		if _, err := accounts.RenewDueAccounts(); err != nil {
			t.Fatal(err)
		}
		current, err = accounts.GetAccountByEmail(account.Email)
		if err != nil || current.AutoRenew || current.AutoRenewCount != 1 || current.ExpiryTime <= time.Now().UnixMilli() {
			t.Fatalf("last renewal must extend the account and turn off the switch: %+v, %v", current, err)
		}
	}
}

func TestLowQuotaNoticeUsesClientOwnerAndPositiveBalance(t *testing.T) {
	accounts := newAccountsDB(t)
	db := database.GetDB()
	var owner model.User
	if err := db.Where("is_panel_owner").First(&owner).Error; err != nil {
		t.Fatal(err)
	}
	admin := model.User{Username: "low-quota-admin", Enable: true, Permissions: model.PermAccessInbounds}
	if err := db.Create(&admin).Error; err != nil {
		t.Fatal(err)
	}
	for _, entry := range []struct {
		email       string
		owner       int
		total, used int64
	}{
		{"only-low", admin.Id, 2 * gb, 2*gb - 1234},
		{"full-gigabyte", admin.Id, 2 * gb, gb},
		{"used-up", admin.Id, gb, gb},
		{"unlimited", admin.Id, 0, 0},
		{"owners-low", owner.Id, gb, 1234},
	} {
		if _, err := accounts.SaveAccountWithoutInbound(map[string]any{"email": entry.email, "enable": true, "totalGB": float64(entry.total)}, entry.owner); err != nil {
			t.Fatal(err)
		}
		if err := db.Model(&xray.ClientTraffic{}).Where("email=?", entry.email).Update("up", entry.used).Error; err != nil {
			t.Fatal(err)
		}
	}
	activity := ActivityService{}
	for user, want := range map[*model.User]string{&admin: "only-low", &owner: "owners-low"} {
		notice, err := activity.LowQuotaNotice(user)
		if err != nil || notice.Count != 1 || len(notice.Names) != 1 || notice.Names[0] != want {
			t.Fatalf("unexpected low quota notice for %s: %+v, %v", user.Username, notice, err)
		}
		rows, err := activity.LowQuotaClients(user, 0)
		if err != nil || len(rows) != 1 || rows[0].Email != want || rows[0].Remaining <= 0 {
			t.Fatalf("unexpected low quota rows for %s: %+v, %v", user.Username, rows, err)
		}
	}
	if err := activity.SetLowQuotaNotices(&admin, false); err != nil {
		t.Fatal(err)
	}
	if err := db.First(&admin, admin.Id).Error; err != nil {
		t.Fatal(err)
	}
	if notice, err := activity.LowQuotaNotice(&admin); err != nil || notice.Count != 0 {
		t.Fatalf("disabled low quota notice: %+v, %v", notice, err)
	}
}

func TestLowValidityNoticeOnlyIncludesActiveOwnedClientsWithinOneDay(t *testing.T) {
	accounts := newAccountsDB(t)
	db := database.GetDB()
	var owner model.User
	if err := db.Where("is_panel_owner").First(&owner).Error; err != nil {
		t.Fatal(err)
	}
	manager := model.User{Username: "manager-with-clients", Enable: true, Permissions: model.PermAccessInbounds}
	if err := db.Create(&manager).Error; err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	for _, entry := range []struct {
		email   string
		owner   int
		hours   time.Duration
		enabled bool
		used    int64
	}{
		{"expires-soon", manager.Id, 12, true, 0},
		{"other-owner", owner.Id, 12, true, 0},
		{"already-expired", manager.Id, -1, true, 0},
		{"expires-tomorrow", manager.Id, 25, true, 0},
		{"disabled", manager.Id, 12, false, 0},
		{"quota-exhausted", manager.Id, 12, true, gb},
	} {
		if _, err := accounts.SaveAccountWithoutInbound(map[string]any{"email": entry.email, "enable": entry.enabled, "comment": "Account note", "totalGB": float64(gb), "expiryTime": float64(now.Add(entry.hours * time.Hour).UnixMilli())}, entry.owner); err != nil {
			t.Fatal(err)
		}
		if err := db.Model(&xray.ClientTraffic{}).Where("email = ?", entry.email).Update("up", entry.used).Error; err != nil {
			t.Fatal(err)
		}
	}
	activity := ActivityService{}
	if notice, err := activity.LowValidityNotice(&manager); err != nil || notice.Count != 1 || len(notice.Names) != 1 || notice.Names[0] != "expires-soon" {
		t.Fatalf("unexpected validity notice: %+v, %v", notice, err)
	}
	if err := activity.SetLowValidityNotices(&manager, false); err != nil {
		t.Fatal(err)
	}
	if err := db.First(&manager, manager.Id).Error; err != nil || manager.LowQuotaNoticesDisabled || !manager.LowValidityNoticesDisabled {
		t.Fatalf("expiry settings must be independent of quota settings: %+v, %v", manager, err)
	}
	if notice, err := activity.LowValidityNotice(&manager); err != nil || notice.Count != 0 {
		t.Fatalf("disabled notice is still visible: %+v, %v", notice, err)
	}
	if rows, err := activity.LowValidityClients(&manager, 0); err != nil || len(rows) != 1 || rows[0].Email != "expires-soon" || rows[0].Comment != "Account note" || rows[0].ExpiryTime != now.Add(12*time.Hour).UnixMilli() {
		t.Fatalf("unexpected expiry list: %+v, %v", rows, err)
	}
}

func TestAutomaticRenewalPackageOverridesPersistAndInherit(t *testing.T) {
	svc := newAccountsDB(t)
	oldExpiry := time.Now().Add(14 * 24 * time.Hour).UnixMilli()
	account := renewFixture(t, svc, 10*gb, oldExpiry, 30*dayMillis, true)
	const telegramID = int64(123456)
	if err := database.GetDB().Table("accounts").Where("id=?", account.Id).UpdateColumns(map[string]any{"tg_id": telegramID, "telegram_connected_at": time.Now().UnixMilli()}).Error; err != nil {
		t.Fatal(err)
	}
	quota, duration := int64(20*gb), int64(30*dayMillis)
	limit := 2
	if err := svc.ConfigureAutoRenewPlan(account.Email, true, &limit, &AutoRenewPlan{Quota: &quota, Duration: &duration}); err != nil {
		t.Fatal(err)
	}
	started := time.Now().UnixMilli()
	if _, err := svc.RenewDueAccounts(); err != nil {
		t.Fatal(err)
	}
	got, err := svc.GetAccountByEmail(account.Email)
	traffic := accountTrafficOf(t, account.Email)
	if err != nil || got.TotalGB != quota || got.RenewalDuration != duration || got.AutoRenewCount != 1 ||
		traffic.Total != quota || traffic.Up != 0 || traffic.Down != 0 || traffic.ExpiryTime != got.ExpiryTime || got.SubID != account.SubID {
		t.Fatalf("custom renewal: account=%+v traffic=%+v err=%v", got, traffic, err)
	}
	if got.LastRenewedAt < started || got.ExpiryTime != got.LastRenewedAt+duration {
		t.Fatalf("replacement package must start a full 30 days from renewal: renewal time=%d, expiry=%d", got.LastRenewedAt, got.ExpiryTime)
	}
	var notice model.TelegramRenewalNotice
	if err := database.GetDB().Where("account_id=? AND NOT reserved", account.Id).Take(&notice).Error; err != nil ||
		notice.TelegramID != telegramID || notice.Quota != quota || notice.Expiry != got.ExpiryTime {
		t.Fatalf("renewal notification did not preserve the new package: %+v %v", notice, err)
	}
	if err := svc.ConfigureAutoRenewPlan(account.Email, true, &limit, &AutoRenewPlan{}); err != nil {
		t.Fatal(err)
	}
	got, err = svc.GetAccountByEmail(account.Email)
	if err != nil || got.AutoRenewQuota != nil || got.AutoRenewDuration != nil || got.AutoRenewCount != 1 {
		t.Fatalf("clear the overrides without advancing or resetting the renewal count: %+v, %v", got, err)
	}
	if err := database.GetDB().Model(&xray.ClientTraffic{}).Where("email = ?", account.Email).
		Update("expiry_time", time.Now().Add(-time.Minute).UnixMilli()).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RenewDueAccounts(); err != nil {
		t.Fatal(err)
	}
	got, err = svc.GetAccountByEmail(account.Email)
	if err != nil || got.TotalGB != quota || got.RenewalDuration != duration || got.AutoRenewCount != 2 {
		t.Fatalf("blank overrides reuse the current package: %+v, %v", got, err)
	}
}

func TestAutomaticRenewalConcurrentLimitsPersist(t *testing.T) {
	accounts := newAccountsDB(t)
	db := database.GetDB()
	expiry := time.Now().Add(time.Hour).UnixMilli()
	names := []string{"limit-one", "limit-two", "limit-three"}
	for i, email := range names {
		_, err := accounts.SaveAccountWithoutInbound(map[string]any{
			"email": email, "enable": true, "totalGB": float64(5 * gb),
			"expiryTime": float64(expiry), "renewalDuration": float64(dayMillis),
		})
		if err != nil {
			t.Fatal(err)
		}
		limit, quota := i+1, int64((i+2)*gb)
		if err := accounts.ConfigureAutoRenewPlan(email, true, &limit, &AutoRenewPlan{Quota: &quota}); err != nil {
			t.Fatal(err)
		}
	}
	restart := func() {
		t.Helper()
		if err := database.CloseDB(); err != nil {
			t.Fatal(err)
		}
		if err := database.InitDB(config.GetDBPath()); err != nil {
			t.Fatal(err)
		}
		db = database.GetDB()
	}
	assertRound := func(round int) {
		t.Helper()
		for i, email := range names {
			account, err := accounts.GetAccountByEmail(email)
			if err != nil || account.AutoRenewLimit != i+1 || account.AutoRenewCount != min(round, i+1) ||
				account.AutoRenew != (round < i+1) || account.AutoRenewQuota == nil || *account.AutoRenewQuota != int64((i+2)*gb) {
				t.Fatalf("round %d %s: %+v, %v", round, email, account, err)
			}
			if round > 0 && account.TotalGB != int64((i+2)*gb) {
				t.Fatalf("round %d %s: the configured renewal quota was not applied", round, email)
			}
		}
	}
	restart()
	assertRound(0)
	if err := db.Exec(`CREATE TRIGGER test_fail_renew BEFORE UPDATE OF auto_renew_count ON accounts
		WHEN NEW.email='limit-one' AND NEW.auto_renew_count>OLD.auto_renew_count BEGIN
		SELECT RAISE(ABORT,'simulated renewal failure'); END`).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&xray.ClientTraffic{}).Where("email=?", names[0]).Update("expiry_time", 1).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := accounts.RenewDueAccounts(); err != nil {
		t.Fatal(err)
	}
	assertRound(0)
	if err := db.Exec("DROP TRIGGER test_fail_renew").Error; err != nil {
		t.Fatal(err)
	}
	for round := 1; round <= 4; round++ {
		if err := db.Model(&xray.ClientTraffic{}).Where("email IN ?", names).Update("expiry_time", 1).Error; err != nil {
			t.Fatal(err)
		}
		var workers sync.WaitGroup
		for range 6 {
			workers.Go(func() {
				if _, err := accounts.RenewDueAccounts(); err != nil {
					t.Error(err)
				}
			})
		}
		workers.Wait()
		assertRound(round)
	}
	restart()
	assertRound(4)
}
