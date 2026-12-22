package controller

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/mhsanaei/3x-ui/v2/licensing"
)

func TestLicenseReadOnlyRoutes(t *testing.T) {
	defer licensing.Configure("", "", "")
	key := base64.RawURLEncoding.EncodeToString(make([]byte, 32))
	if err := licensing.Configure("https://license.example/v1/status", key, filepath.Join(t.TempDir(), "license.token")); err != nil {
		t.Fatal(err)
	}
	for _, base := range []string{"/", "/private/"} {
		router := gin.New()
		group := router.Group(base)
		group.Use(LicenseWrites(base))
		routes := []struct {
			method string
			path   string
			code   int
		}{
			{http.MethodPost, "/panel/license", 204},
			{http.MethodPost, "/panel/api/inbounds/add", 403},
			{http.MethodPost, "/panel/api/inbounds/renewClient/alice", 403},
			{http.MethodPost, "/panel/api/backuptotgbot", 204},
			{http.MethodPost, "/panel/api/activity/notices/dismiss", 204},
			{http.MethodPost, "/panel/xray/testOutbound", 204},
			{http.MethodPost, "/panel/xray/update", 403},
			{http.MethodPost, "/node-agent/sync", 204},
			{http.MethodGet, "/panel/clients", 204},
		}
		for _, route := range routes {
			group.Handle(route.method, route.path, func(c *gin.Context) { c.Status(204) })
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(route.method, base+route.path[1:], nil))
			if response.Code != route.code {
				t.Errorf("%s %s%s returned %d, want %d", route.method, base, route.path, response.Code, route.code)
			}
		}
	}
}
