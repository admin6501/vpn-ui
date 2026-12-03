package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/mhsanaei/3x-ui/v2/web/service"
	"github.com/mhsanaei/3x-ui/v2/web/session"
)

func (a *InboundController) telegramConnection(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	connection, err := (&service.Tgbot{}).TelegramConnection(c.Param("email"))
	jsonObj(c, connection, err)
}

func (a *InboundController) generateTelegramConnection(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	connection, err := (&service.Tgbot{}).GenerateTelegramLink(c.Request.Context(), session.GetLoginUser(c), c.Param("email"))
	jsonObj(c, connection, err)
}

func (a *InboundController) disconnectTelegramConnection(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	err := (&service.Tgbot{}).DisconnectTelegram(session.GetLoginUser(c), c.Param("email"))
	jsonMsg(c, "", err)
}
