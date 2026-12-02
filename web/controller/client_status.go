package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"github.com/mhsanaei/3x-ui/v2/web/service"
	"github.com/mhsanaei/3x-ui/v2/web/session"
	"gorm.io/gorm"
)

func (a *InboundController) setAccountStatus(c *gin.Context) {
	var body struct {
		Email string `json:"email" form:"email" binding:"required"`
		Op    string `json:"op" form:"op" binding:"required,oneof=enable disable freeze unfreeze"`
	}
	if err := c.ShouldBind(&body); err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	user := session.GetLoginUser(c)
	if body.Op == "freeze" || body.Op == "unfreeze" {
		if !canFreezeClients(user) {
			deny(c, http.StatusForbidden, "pages.admins.forbidden", landingPath(c))
			return
		}
	} else if !authorizePermission(c, model.PermEditClient) {
		return
	}
	ids, err := accountService.SetAccountStatus(user, body.Email, body.Op, clientAuditOperation(c))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		denyNotFound(c)
		return
	}
	if errors.Is(err, service.ErrAccountStatusExhausted) {
		pureJsonMsg(c, http.StatusOK, false, I18nWeb(c, "depleted"))
		return
	}
	if err == nil && len(ids) != 0 {
		a.reconcileForInbounds(ids, true)
	}
	jsonMsg(c, "", err)
}
