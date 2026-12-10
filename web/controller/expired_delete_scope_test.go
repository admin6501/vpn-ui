package controller

import (
	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/xray"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mhsanaei/3x-ui/v2/database/model"
)

func TestExpiredAccountDeleteScope(t *testing.T) {
	owner := &model.User{Id: 1, Enable: true, IsPanelOwner: true, IsSuperAdmin: true}
	admin := &model.User{Id: 2, Enable: true, IsSuperAdmin: true}
	rep := &model.User{Id: 3, Enable: true, IsReseller: true}
	noPermission := &model.User{Id: 4, Enable: true}
	for _, tc := range []struct {
		actor           *model.User
		scope           string
		requested, want int
		all, denied     bool
	}{
		{owner, "own", 0, 1, false, false},
		{owner, "all", 0, 0, true, false},
		{owner, "owner", 2, 2, false, false},
		{admin, "own", 0, 2, false, false},
		{admin, "all", 0, 0, false, true},
		{rep, "own", 0, 3, false, false},
		{rep, "owner", 2, 0, false, true},
		{rep, "own", 1, 0, false, true},
		{noPermission, "own", 0, 0, false, true},
		{owner, "", 0, 0, false, true},
	} {
		got, all, err := expiredAccountDeleteScope(tc.actor, tc.scope, tc.requested)
		if got != tc.want || all != tc.all || (err != nil) != tc.denied {
			t.Errorf("actor %d scope %q owner %d: got %d,%v,%v", tc.actor.Id, tc.scope, tc.requested, got, all, err)
		}
	}
}

func TestScopedExpiredDeleteKeepsOtherOwnersAndActiveAccounts(t *testing.T) {
	f := newIdorFixture(t)
	db := database.GetDB()
	past := time.Now().Add(-time.Hour).UnixMilli()
	future := time.Now().Add(time.Hour).UnixMilli()
	for _, tc := range []struct {
		email         string
		owner         int
		usage, expiry int64
	}{
		{"own-by-date", f.ali.Id, 0, past},
		{"own-by-quota", f.ali.Id, 10, future},
		{"own-active", f.ali.Id, 1, future},
		{"other-expired", f.ali.Id + 1000, 10, past},
	} {
		account := model.Account{Email: tc.email, OwnerAdminID: tc.owner, OwnerConfirmed: true, Enable: true}
		if err := db.Create(&account).Error; err != nil {
			t.Fatal(err)
		}
		traffic := xray.ClientTraffic{Email: tc.email, Total: 10, Down: tc.usage, ExpiryTime: tc.expiry, Enable: true}
		if err := db.Create(&traffic).Error; err != nil {
			t.Fatal(err)
		}
	}
	path := "/panel/api/inbounds/deleteExpiredAccounts"
	r := f.as(t, f.ali, http.MethodPost, path, "scope=own")
	if !strings.Contains(r.Body.String(), `"deleted":2`) {
		t.Fatalf("expected two owned expired clients to be deleted: %s", r.Body.String())
	}
	for _, email := range []string{"own-active", "other-expired"} {
		var n int64
		if err := db.Model(&model.Account{}).Where("email=?", email).Count(&n).Error; err != nil || n != 1 {
			t.Fatalf("unexpected removal of %s: %v", email, err)
		}
	}
}
