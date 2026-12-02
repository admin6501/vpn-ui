package controller

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"github.com/mhsanaei/3x-ui/v2/web/service"
)

func TestClientFreezeRequiresGrantAndOwnership(t *testing.T) {
	f := newResellerFixture(t)
	db := database.GetDB()
	for _, account := range []model.Account{
		{Email: f.aliEmail, OwnerAdminID: f.ali.Id, OwnerConfirmed: true},
		{Email: f.saraEmail},
	} {
		if err := db.Create(&account).Error; err != nil {
			t.Fatal(err)
		}
	}
	request := func(user *model.User, endpoint, operation string, emails ...string) string {
		t.Helper()
		payload := service.BulkClientUpdateRequest{Op: operation}
		for _, email := range emails {
			payload.Targets = append(payload.Targets, service.BulkClientTarget{InboundId: f.aliInbound.Id, Email: email})
		}
		data, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		response := f.as(t, user, http.MethodPost, "/panel/api/inbounds/"+endpoint, url.Values{"data": {string(data)}}.Encode())
		return response.Body.String()
	}
	expect := func(user *model.User, endpoint, operation, want string, emails ...string) {
		t.Helper()
		if result := request(user, endpoint, operation, emails...); !strings.Contains(result, want) {
			t.Fatalf("%s %s %s: expected %s, got %s", user.Username, endpoint, operation, want, result)
		}
	}

	f.ali.Permissions = model.PermBulkOperation
	expect(f.ali, "bulkUpdateClients", "freeze", `"success":false`, f.aliEmail)
	f.ali.Permissions = model.PermAccessInbounds
	f.ali.AllowFreezeClient = true
	expect(f.ali, "bulkUpdateClients", "freeze", `"success":false`, f.aliEmail, f.saraEmail)
	expect(f.ali, "bulkUpdateClients", "freeze", `"applied":1`, f.aliEmail)
	expect(f.ali, "bulkUpdateClients", "unfreeze", `"applied":1`, f.aliEmail)

	expect(f.sara, "bulkPreview", "freeze", `"success":false`, f.saraEmail)
	expect(f.sara, "bulkUpdateClients", "freeze", `"success":false`, f.saraEmail)
	f.sara.AllowFreezeClient = true
	expect(f.sara, "bulkPreview", "freeze", `"success":false`, f.aliEmail)
	expect(f.sara, "bulkUpdateClients", "freeze", `"success":false`, f.aliEmail)
	expect(f.sara, "bulkUpdateClients", "freeze", `"applied":1`, f.saraEmail)
	expect(f.sara, "bulkUpdateClients", "unfreeze", `"applied":1`, f.saraEmail)
}
