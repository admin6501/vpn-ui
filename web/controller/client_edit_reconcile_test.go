package controller

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"github.com/mhsanaei/3x-ui/v2/web/locale"
)

func TestClientEditQueuesOnlyNonRestrictiveSaves(t *testing.T) {
	env := newBulkMembershipEnv(t)
	inbound := seedMembershipInbound(t, env.admin.Id, model.VLESS, 48822, "")
	const email = "client-edit@example.com"
	entry := map[string]any{
		"email": email, "enable": true, "totalGB": float64(1 << 30),
		"uuid": "0e5cd5ff-4dd0-4e1a-9d94-0b0e1a1f2b3c",
	}
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("LOGIN_USER_ROW", env.admin)
		c.Set("base_path", "/")
		c.Set("I18n", func(_ locale.I18nType, key string, _ ...string) string { return key })
		c.Next()
	})
	inbounds := NewInboundController(router.Group("/panel/api/inbounds"))
	api := &APIController{inboundController: inbounds}
	drain := api.EnableClientEditReconciliation()
	save := func() {
		t.Helper()
		body := clientBody(t, 0, entry, []int{inbound.Id}, false)
		req := httptest.NewRequest(http.MethodPost, "/panel/api/inbounds/saveAccount", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("X-Requested-With", "XMLHttpRequest")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		var message map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &message); err != nil {
			t.Fatal(err)
		}
		mustSucceed(t, message, "saving client")
	}

	save()
	if len(inbounds.clientEdits.inbounds) != 0 {
		t.Fatal("new client should be applied as before")
	}
	entry["totalGB"] = float64(2 << 30)
	save()
	entry["comment"] = "Second edit"
	save()
	if !slices.Equal(inbounds.clientEdits.inbounds, []int{inbound.Id}) {
		t.Fatalf("edits should be coalesced, got %v", inbounds.clientEdits.inbounds)
	}
	if traffic := accountTraffic(t, email); traffic.Total != 2<<30 {
		t.Fatalf("quota was not saved before reconciliation: %d", traffic.Total)
	}
	drain()
	if len(inbounds.clientEdits.inbounds) != 0 {
		t.Fatal("scheduler did not drain pending edits")
	}
	entry["speedLimitDown"] = 512.5
	entry["speedLimitUp"] = 0
	save()
	account, err := accountService.GetAccountByEmail(email)
	if err != nil || account == nil || account.SpeedLimitDown == nil || *account.SpeedLimitDown != 512.5 ||
		account.SpeedLimitUp == nil || *account.SpeedLimitUp != 0 {
		t.Fatalf("panel did not save both directional rates: %+v, %v", account, err)
	}
	entry["totalGB"] = float64(1 << 30)
	save()
	entry["enable"] = false
	save()
	if len(inbounds.clientEdits.inbounds) != 0 {
		t.Fatal("quota reduction and disabling must be applied in the request")
	}
}

func TestClientEditIdentifiesRateOnlyChanges(t *testing.T) {
	down, up, unlimited := 512.5, 1024.0, 0.0
	before := &model.Account{Email: "live@example.test", Enable: true}
	after := *before
	after.SpeedLimitDown, after.SpeedLimitUp = &down, &up
	after.UpdatedAt++
	if !rateOnlyClientEdit(before, &after) {
		t.Fatal("activating a rate must use the live sidecar")
	}
	capped := after
	after.SpeedLimitUp = &unlimited
	if !rateOnlyClientEdit(&capped, &after) {
		t.Fatal("clearing one direction must use the live sidecar")
	}
	after.Enable = false
	if rateOnlyClientEdit(&capped, &after) {
		t.Fatal("disabling a client must still reconcile admission")
	}
}
