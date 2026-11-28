package controller

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"github.com/mhsanaei/3x-ui/v2/web/service"
)

func TestGatewayUsesXraySettingsPermission(t *testing.T) {
	newPermTestDB(t)
	template := func(balancers string) string {
		return fmt.Sprintf(`{"api":{"tag":"api","services":["StatsService"]},
			"outbounds":[{"tag":"primary","protocol":"freedom"},{"tag":"backup","protocol":"freedom"}],
			"routing":{"rules":[],"balancers":%s}}`, balancers)
	}
	gateway := func(latency int) string {
		return template(fmt.Sprintf(`[{"tag":"edge","primaryTag":"primary","selector":["backup"],
			"strategy":{"type":"gateway","settings":{"latencyMs":%d,"intervalSeconds":5,
			"attempts":1,"emergencyIntervalSeconds":5,"emergencyAttempts":1}}}]`, latency))
	}
	settings := &service.XraySettingService{}
	submit := func(user *model.User, config string) *httptest.ResponseRecorder {
		router := gin.New()
		router.Use(withUser(user))
		NewXraySettingController(router.Group("/panel"))
		values := url.Values{"xraySetting": {config}}
		req := httptest.NewRequest(http.MethodPost, "/panel/xray/update", strings.NewReader(values.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("X-Requested-With", "XMLHttpRequest")
		result := httptest.NewRecorder()
		router.ServeHTTP(result, req)
		return result
	}
	delegate := &model.User{Id: 42, Username: "xray-admin", Enable: true, Permissions: model.PermXraySettings}
	for _, config := range []string{gateway(100), gateway(180), template("[]")} {
		result := submit(delegate, config)
		if result.Code != http.StatusOK || !strings.Contains(result.Body.String(), `"success":true`) {
			t.Fatalf("Xray administrator could not create, edit or delete gateway: %d %s", result.Code, result.Body.String())
		}
		if saved, err := settings.GetXrayConfigTemplate(); err != nil || saved != config {
			t.Fatalf("Xray update was not saved: %v, %s", err, saved)
		}
	}
	unprivileged := &model.User{Id: 43, Username: "ordinary-admin", Enable: true}
	result := submit(unprivileged, gateway(100))
	if !strings.Contains(result.Body.String(), `"success":false`) {
		t.Fatalf("admin without Xray permissions could change a balancer: %d %s", result.Code, result.Body.String())
	}
	if saved, err := settings.GetXrayConfigTemplate(); err != nil || saved != template("[]") {
		t.Fatalf("denied request changed Xray settings: %v, %s", err, saved)
	}
}
