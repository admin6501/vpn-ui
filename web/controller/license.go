package controller

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/mhsanaei/3x-ui/v2/licensing"
	"github.com/mhsanaei/3x-ui/v2/logger"
)

func RegisterLicenseRoutes(panel *gin.RouterGroup) {
	panel.GET("/license", requirePanelOwner(), showLicense)
	panel.POST("/license", requirePanelOwner(), updateLicense)
}

func showLicense(c *gin.Context) {
	client, required := licensing.Current()
	data := gin.H{"licenseRequired": required}
	if client != nil {
		data["licenseReady"] = true
		data["licenseStatus"] = client.Status()
		data["licenseHasKey"] = client.HasKey()
		if id, err := client.InstallationID(); err == nil {
			data["licenseInstallationID"] = id
		}
	}
	c.Header("Cache-Control", "no-store")
	html(c, "license.html", "VPN-UI License", data)
}

func updateLicense(c *gin.Context) {
	client, _ := licensing.Current()
	if client == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"success": false, "msg": "License service is not configured"})
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	var body struct {
		Token string `form:"token" json:"token"`
	}
	if err := c.ShouldBind(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "msg": "Invalid license request"})
		return
	}
	if body.Token == "" {
		if err := client.Refresh(c.Request.Context()); err != nil {
			logger.Warningf("Manual license refresh failed: %v", err)
			c.JSON(http.StatusServiceUnavailable, gin.H{"success": false, "msg": "Could not check the stored license"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"success": true, "obj": client.Status()})
		return
	}
	status, err := client.Activate(c.Request.Context(), body.Token)
	if err != nil {
		logger.Warningf("License activation failed: %v", err)
		c.JSON(http.StatusServiceUnavailable, gin.H{"success": false, "msg": "Could not activate this license"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": status.State == "valid", "obj": status, "current": client.Status()})
}

// LicenseWrites protects the panel management surface without stopping traffic,
// subscription serving, node reports, or license recovery.
func LicenseWrites(basePath string) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := strings.TrimPrefix(c.FullPath(), strings.TrimRight(basePath, "/")+"/")
		method := c.Request.Method
		if !strings.HasPrefix(path, "panel/") || method == http.MethodGet ||
			method == http.MethodHead || method == http.MethodOptions ||
			licenseRecoveryOrRead(path) || licensing.WritesAllowed() {
			c.Next()
			return
		}
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"success": false, "code": "license_required", "msg": "An active license is required for this change",
			"licenseUrl": strings.TrimRight(basePath, "/") + "/panel/license",
		})
	}
}

func licenseRecoveryOrRead(path string) bool {
	switch path {
	case "panel/license", "panel/api/backuptotgbot", "panel/setting/twoFactor",
		"panel/setting/all", "panel/setting/defaultSettings", "panel/xray/",
		"panel/api/activity/notices/dismiss", "panel/xray/testOutbound",
		"panel/api/inbounds/clientIps/:email", "panel/server/logs/:count", "panel/server/xraylogs/:count":
		return true
	default:
		return false
	}
}
