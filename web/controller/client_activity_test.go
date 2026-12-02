package controller

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"github.com/mhsanaei/3x-ui/v2/web/locale"
	"github.com/mhsanaei/3x-ui/v2/web/service"
)

func TestClientActivitySettingOnCreateAndEdit(t *testing.T) {
	f := newIdorFixture(t)
	const email = "client-activity-route@example.test"
	saveBody := url.Values{
		"noInbounds": {"true"},
		"settings":   {fmt.Sprintf(`{"clients":[{"email":%q,"enable":true}]}`, email)},
	}.Encode()
	owner := &model.User{Id: 1, Enable: true, IsSuperAdmin: true, IsPanelOwner: true}
	ungranted := &model.User{Id: f.reza.Id, Enable: true, IsSuperAdmin: true}
	save := "/panel/api/inbounds/saveAccount?recordClientActivity="
	response := f.as(t, ungranted, http.MethodPost, save+"true", saveBody)
	if strings.Contains(response.Body.String(), `"success":true`) {
		t.Fatal("administrator without the activity grant activated collection")
	}
	db := database.GetDB()
	var found int64
	if err := db.Model(&model.Account{}).Where("email = ?", email).Count(&found).Error; err != nil || found != 0 {
		t.Fatalf("rejected create wrote an account: %d %v", found, err)
	}

	for _, enabled := range []bool{true, false} {
		response := f.as(t, owner, http.MethodPost, save+fmt.Sprint(enabled), saveBody)
		if !strings.Contains(response.Body.String(), `"success":true`) {
			t.Fatalf("could not save activity setting: %s", response.Body.String())
		}
		var account model.Account
		if err := db.Where("email = ?", email).First(&account).Error; err != nil || (account.ActivitySince > 0) != enabled {
			t.Fatalf("saved setting differs from %v: %v", enabled, err)
		}

		checkRead := func(user *model.User, expectedSuccess bool) {
			t.Helper()
			r := gin.New()
			r.Use(func(c *gin.Context) {
				c.Set("LOGIN_USER_ROW", user)
				c.Set("base_path", "/")
				c.Set("I18n", func(_ locale.I18nType, key string, _ ...string) string { return key })
			})
			registerActivityRoutes(r.Group("/panel/api"))
			request := httptest.NewRequest(http.MethodGet, "/panel/api/activity/clientConnections/preference/"+email, nil)
			request.Header.Set("X-Requested-With", "XMLHttpRequest")
			reply := httptest.NewRecorder()
			r.ServeHTTP(reply, request)
			var result struct {
				Success bool
				Obj     bool
			}
			if err := json.Unmarshal(reply.Body.Bytes(), &result); err != nil || result.Success != expectedSuccess ||
				(expectedSuccess && result.Obj != enabled) || (expectedSuccess && reply.Header().Get("Cache-Control") != "no-store") {
				t.Fatalf("unexpected preference response: %s", reply.Body.String())
			}
		}
		checkRead(owner, true)
		checkRead(ungranted, false)
	}
}

func TestClientActivityOnlineGeoIsOwnerOnly(t *testing.T) {
	f := newIdorFixture(t)
	owner := &model.User{Id: 1, Enable: true, IsSuperAdmin: true, IsPanelOwner: true}
	f.reza.AllowClientActivity = true
	if service.ClientActivityOnlineGeoEnabled() {
		t.Fatal("online lookup is enabled before the owner opted in")
	}

	r := gin.New()
	var caller *model.User
	r.Use(func(c *gin.Context) {
		c.Set("LOGIN_USER_ROW", caller)
		c.Set("I18n", func(_ locale.I18nType, key string, _ ...string) string { return key })
	})
	registerActivityRoutes(r.Group("/panel/api"))
	post := func(user *model.User, body string) bool {
		t.Helper()
		caller = user
		request := httptest.NewRequest(http.MethodPost, "/panel/api/activity/clientConnections/geo", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("X-Requested-With", "XMLHttpRequest")
		reply := httptest.NewRecorder()
		r.ServeHTTP(reply, request)
		return strings.Contains(reply.Body.String(), `"success":true`)
	}
	if post(f.reza, `{"enabled":true}`) || post(owner, `{}`) || service.ClientActivityOnlineGeoEnabled() {
		t.Fatal("unauthorized or incomplete update enabled online lookup")
	}
	if !post(owner, `{"enabled":true}`) || !service.ClientActivityOnlineGeoEnabled() {
		t.Fatal("the owner's opt-in was not persisted")
	}
	if !post(owner, `{"enabled":false}`) || service.ClientActivityOnlineGeoEnabled() {
		t.Fatal("the owner's opt-out was not persisted")
	}
}
