package controller

import (
	"errors"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"github.com/mhsanaei/3x-ui/v2/util/crypto"
	"github.com/mhsanaei/3x-ui/v2/web/entity"
	"github.com/mhsanaei/3x-ui/v2/web/service"
	"github.com/mhsanaei/3x-ui/v2/web/session"
)

// updateUserForm represents the form for updating user credentials.
type updateUserForm struct {
	OldUsername string `json:"oldUsername" form:"oldUsername"`
	OldPassword string `json:"oldPassword" form:"oldPassword"`
	NewUsername string `json:"newUsername" form:"newUsername"`
	NewPassword string `json:"newPassword" form:"newPassword"`
	Code        string `json:"code" form:"code"`
}

// SettingController handles settings and user management operations.
type SettingController struct {
	settingService service.SettingService
	userService    service.UserService
	panelService   service.PanelService
	systemdService service.SystemdService
	sslService     service.SSLService
}

// NewSettingController creates a new SettingController and initializes its routes.
func NewSettingController(g *gin.RouterGroup) *SettingController {
	a := &SettingController{}
	a.initRouter(g)
	return a
}

// initRouter sets up the routes for settings management.
func (a *SettingController) initRouter(g *gin.RouterGroup) {
	// defaultSettings is deliberately OUTSIDE the permission gate below, on its own
	// group so the exemption cannot be undone by moving a line.
	//
	// It serves the read-only defaults every page that renders clients needs
	// (expiry/traffic warning thresholds, subscription URIs, date picker, page
	// size), and the inbounds page is reachable by resellers and by delegated
	// admins who hold no PermPanelSettings. Gating it meant their page load always
	// fired one request they could never pass: the panel toasted "you do not have
	// permission" on every visit, and - worse than the noise - the reply never
	// landed, so subSettings stayed disabled and their accounts showed no
	// subscription link or QR at all.
	//
	// Login is still required: this group descends from /panel, which carries
	// checkLogin. The response is trimmed for callers without PermPanelSettings.
	g.Group("/setting").POST("/defaultSettings", a.getDefaultSettings)
	// Personal security is available to every authenticated account, independently
	// of permission to read or change shared panel settings.
	securityLimiter := newLoginLimiter().middleware()
	personal := g.Group("/setting")
	personal.Use((&BaseController{}).checkLogin)
	personal.POST("/twoFactor", securityLimiter, a.updateTwoFactor)
	personal.POST("/password", securityLimiter, a.changePassword)
	personal.GET("/telegramManager", a.telegramManagerProfile)
	personal.POST("/telegramManager", a.saveTelegramManagerBrand)
	personal.POST("/telegramManager/link", securityLimiter, a.telegramManagerLink)
	personal.POST("/telegramManager/disconnect", securityLimiter, a.disconnectTelegramManager)

	g = g.Group("/setting")
	g.Use(requirePerm(model.PermPanelSettings))

	g.POST("/all", a.getAllSetting)
	g.POST("/update", a.updateSetting)
	g.POST("/updateUser", securityLimiter, a.updateUser)
	g.POST("/restartPanel", a.restartPanel)
	// Its own route rather than a field in AllSetting: the switch is on the
	// inbounds page, which never loads the settings blob, so posting through
	// /update would mean fetching every setting just to send them all back -
	// and any field that round trip got wrong would be saved along with it.
	g.POST("/inboundForm", a.setLegacyInboundForm)
	g.GET("/getDefaultJsonConfig", a.getDefaultXrayConfig)
	g.GET("/inboundTags", a.getInboundTags)
	g.GET("/telegramFeatures", requirePanelOwner(), a.listTelegramFeatures)
	g.POST("/telegramFeatures", requirePanelOwner(), a.updateTelegramFeatures)
	g.GET("/telegramOutboundTags", requirePanelOwner(), a.getTelegramOutboundTags)
	g.GET("/service", a.serviceStatus)
	g.GET("/service/log", a.serviceLog)
	// The panel-settings grant intentionally includes systemd and SSL management.
	// Administrator-account ownership is protected by its own separate routes.
	g.POST("/service", a.saveService)
	g.GET("/ssl/status", a.sslStatus)
	g.GET("/ssl/run-status", a.sslRunStatus)
	// A POST only because it carries the identifier list. It contacts no CA and
	// changes nothing, so it is a read.
	g.POST("/ssl/preflight", a.sslPreflight)
	// Also a read: it probes this host and reports which validation method it
	// would use for a set of names, without contacting anything.
	g.POST("/ssl/suggest", a.sslSuggest)
	g.GET("/ssl/consumers", a.sslConsumers)
	g.POST("/ssl/start", a.sslStart)
	g.POST("/ssl/use-managed", a.sslUseManaged)
	// The other half of the switch: clearing a listener's setting so it stops
	// serving TLS at all. Same gate, because it decides the panel's own identity.
	g.POST("/ssl/unassign", a.sslUnassign)
	g.POST("/ssl/rollback", a.sslRollback)
	// Deleting a certificate takes private keys off disk and can strand a listener,
	// so it uses the same explicit panel-settings grant as other SSL mutations.
	g.POST("/ssl/delete-profile", a.sslDeleteProfile)
	g.POST("/ssl/adopt", a.sslAdopt)
	// Taking over what deploy.sh and vpn-ui.sh installed. Writes certificate
	// material and can re-point a listener, so it takes the same gate as issuing.
	g.POST("/ssl/sync", a.sslSync)
	g.POST("/ssl/auto-renew", a.sslAutoRenew)
	g.POST("/ssl/nickname", a.sslNickname)
}

// getInboundTags supplies the metadata LDAP settings need without requiring
// inbound-management access or exposing clients, credentials or daemon configs.
func (a *SettingController) getInboundTags(c *gin.Context) {
	rows := make([]struct {
		Tag      string         `json:"tag"`
		Protocol model.Protocol `json:"protocol"`
		Port     int            `json:"port"`
	}, 0)
	err := database.GetDB().Model(&model.Inbound{}).Select("tag, protocol, port").Order("tag").Find(&rows).Error
	jsonObj(c, rows, err)
}

func (a *SettingController) getTelegramOutboundTags(c *gin.Context) {
	tags, err := (&service.XrayService{}).TelegramOutboundTags()
	jsonObj(c, tags, err)
}

// serviceStatus returns the current systemd unit state for the panel.
func (a *SettingController) serviceStatus(c *gin.Context) {
	jsonObj(c, a.systemdService.ServiceState(), nil)
}

// serviceLog returns the live systemd status + journal tail for the panel's unit.
func (a *SettingController) serviceLog(c *gin.Context) {
	jsonObj(c, a.systemdService.ServiceLog(), nil)
}

// saveService writes/updates the panel's systemd unit and applies the enable
// (start-on-boot) and start (run-now) toggles.
func (a *SettingController) saveService(c *gin.Context) {
	var req service.SaveServiceRequest
	if err := c.ShouldBind(&req); err != nil {
		jsonMsg(c, I18nWeb(c, "pages.settings.toasts.modifySettings"), err)
		return
	}
	err := a.systemdService.SaveService(req)
	jsonMsg(c, I18nWeb(c, "pages.settings.toasts.modifySettings"), err)
}

// getAllSetting retrieves all current settings.
func (a *SettingController) getAllSetting(c *gin.Context) {
	allSetting, err := a.settingService.GetAllSetting()
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.settings.toasts.getSettings"), err)
		return
	}
	// 2FA belongs to individual accounts. Never expose the retired global secret,
	// including to an administrator granted full shared panel settings.
	jsonObj(c, publicPanelSettings(allSetting, session.GetLoginUser(c)), nil)
}

func publicPanelSettings(all *entity.AllSetting, actor *model.User) *entity.AllSetting {
	all.TwoFactorEnable = false
	all.TwoFactorToken = ""
	if actor == nil || !actor.IsPanelOwner {
		copyCentralTelegramSettings(all, &entity.AllSetting{})
	}
	return all
}

func copyCentralTelegramSettings(dst, src *entity.AllSetting) {
	dst.TgBotEnable = src.TgBotEnable
	dst.TgBotToken = src.TgBotToken
	dst.TgBotProxy = src.TgBotProxy
	dst.TgBotAPIServer = src.TgBotAPIServer
	dst.TgQuotaWarningGB = src.TgQuotaWarningGB
	dst.TgExpiryWarningDays = src.TgExpiryWarningDays
	dst.TgSupportUsername = src.TgSupportUsername
	dst.TgBrandName = src.TgBrandName
	dst.TgBrandAdvertisement = src.TgBrandAdvertisement
	dst.TgBotChatId = src.TgBotChatId
	dst.TgRunTime = src.TgRunTime
	dst.TgBotBackup = src.TgBotBackup
	dst.TgBotLoginNotify = src.TgBotLoginNotify
	dst.TgCpu = src.TgCpu
	dst.TgLang = src.TgLang
}

// getDefaultSettings retrieves the default settings based on the host.
func (a *SettingController) getDefaultSettings(c *gin.Context) {
	// Panel-settings holders get the whole map; everyone else gets it minus the
	// inbound-authoring cert/key paths they have no route to use.
	full := session.GetLoginUser(c).Can(model.PermPanelSettings)
	result, err := a.settingService.GetDefaultSettings(c.Request.Host, full)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.settings.toasts.getSettings"), err)
		return
	}
	jsonObj(c, result, nil)
}

// updateSetting updates all settings with the provided data.
func (a *SettingController) updateSetting(c *gin.Context) {
	binder := binding.Default(c.Request.Method, c.ContentType())
	actor := session.GetLoginUser(c)
	all, err := a.settingService.EditAllSetting(func(settings *entity.AllSetting) error {
		legacyEnable, legacyToken := settings.TwoFactorEnable, settings.TwoFactorToken
		previous := *settings
		var err error
		if bodyBinder, ok := binder.(binding.BindingBody); ok {
			// A SQLite snapshot retry must bind the same request body again.
			err = c.ShouldBindBodyWith(settings, bodyBinder)
		} else {
			err = c.ShouldBindWith(settings, binder)
		}
		settings.TwoFactorEnable, settings.TwoFactorToken = legacyEnable, legacyToken
		if actor == nil || !actor.IsPanelOwner {
			copyCentralTelegramSettings(settings, &previous)
		}
		return err
	})
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.settings.toasts.modifySettings"), err)
		return
	}
	if c.Query("returnSettings") == "1" {
		jsonMsgObj(c, I18nWeb(c, "pages.settings.toasts.modifySettings"), publicPanelSettings(all, actor), nil)
		return
	}
	jsonMsg(c, I18nWeb(c, "pages.settings.toasts.modifySettings"), nil)
}

// setLegacyInboundForm switches the panel between the old inbound dialog and the
// current one, for everyone. Form-encoded like every other POST the panel makes
// (assets/js/util/index.js stringifies each body), so the flag arrives as a
// string and "true" is the only value that turns it on.
func (a *SettingController) setLegacyInboundForm(c *gin.Context) {
	enabled := c.PostForm("enabled") == "true"
	err := a.settingService.SetLegacyInboundForm(enabled)
	jsonMsg(c, I18nWeb(c, "pages.settings.toasts.modifySettings"), err)
}

// updateUser updates the current user's username and password.
func (a *SettingController) updateUser(c *gin.Context) {
	form := &updateUserForm{}
	err := c.ShouldBind(form)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.settings.toasts.modifySettings"), err)
		return
	}
	user := session.GetLoginUser(c)
	if user.Username != form.OldUsername || !crypto.CheckPasswordHash(user.Password, form.OldPassword) {
		jsonMsg(c, I18nWeb(c, "pages.settings.toasts.modifyUserError"), errors.New(I18nWeb(c, "pages.settings.toasts.originalUserPassIncorrect")))
		return
	}
	if form.NewUsername == "" || form.NewPassword == "" {
		jsonMsg(c, I18nWeb(c, "pages.settings.toasts.modifyUserError"), errors.New(I18nWeb(c, "pages.settings.toasts.userPassMustBeNotEmpty")))
		return
	}
	if user.TwoFactorEnable && !service.VerifyTOTPCode(user.TwoFactorToken, form.Code) {
		jsonMsg(c, I18nWeb(c, "pages.settings.toasts.modifyUserError"),
			errors.New(I18nWeb(c, "pages.settings.security.twoFactorModalError")))
		return
	}
	fresh, err := a.userService.ChangeOwnCredentials(user, form.NewUsername, form.NewPassword)
	if err == nil {
		session.SetLoginUser(c, fresh)
		err = sessions.Default(c).Save()
	}
	jsonMsg(c, I18nWeb(c, "pages.settings.toasts.modifyUser"), err)
}

func (a *SettingController) changePassword(c *gin.Context) {
	var form struct {
		OldPassword string `json:"oldPassword" form:"oldPassword" binding:"required"`
		NewPassword string `json:"newPassword" form:"newPassword" binding:"required"`
		Code        string `json:"code" form:"code"`
	}
	if err := c.ShouldBind(&form); err != nil {
		jsonMsg(c, I18nWeb(c, "pages.settings.toasts.modifyUserError"), err)
		return
	}
	user := session.GetLoginUser(c)
	if !crypto.CheckPasswordHash(user.Password, form.OldPassword) {
		jsonMsg(c, I18nWeb(c, "pages.settings.toasts.modifyUserError"),
			errors.New(I18nWeb(c, "pages.settings.toasts.originalUserPassIncorrect")))
		return
	}
	if user.TwoFactorEnable && !service.VerifyTOTPCode(user.TwoFactorToken, form.Code) {
		jsonMsg(c, I18nWeb(c, "pages.settings.toasts.modifyUserError"),
			errors.New(I18nWeb(c, "pages.settings.security.twoFactorModalError")))
		return
	}
	fresh, err := a.userService.ChangeOwnCredentials(user, "", form.NewPassword)
	if err == nil {
		session.SetLoginUser(c, fresh)
		err = sessions.Default(c).Save()
	}
	jsonMsg(c, I18nWeb(c, "pages.settings.toasts.modifyUser"), err)
}

// restartPanel restarts the panel service after a delay.
func (a *SettingController) restartPanel(c *gin.Context) {
	err := a.panelService.RestartPanel(time.Second * 3)
	jsonMsg(c, I18nWeb(c, "pages.settings.restartPanelSuccess"), err)
}

// getDefaultXrayConfig retrieves the default Xray configuration.
func (a *SettingController) getDefaultXrayConfig(c *gin.Context) {
	defaultJsonConfig, err := a.settingService.GetDefaultXrayConfig()
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.settings.toasts.getSettings"), err)
		return
	}
	jsonObj(c, defaultJsonConfig, nil)
}

// twoFactorForm enrols or clears the CALLER's own TOTP. There is deliberately no
// user id: an admin may only ever change their own second factor, so it comes from
// the session and can never be aimed at someone else.
type twoFactorForm struct {
	Password string `json:"password" form:"password"`
	Enable   bool   `json:"enable" form:"enable"`
	Token    string `json:"token" form:"token"`
	Code     string `json:"code" form:"code"`
}

// updateTwoFactor turns the caller's own TOTP on or off.
func (a *SettingController) updateTwoFactor(c *gin.Context) {
	user := session.GetLoginUser(c)
	if user == nil {
		jsonMsg(c, I18nWeb(c, "pages.settings.security.twoFactor"), errors.New("not logged in"))
		return
	}
	form := &twoFactorForm{}
	if err := c.ShouldBind(form); err != nil {
		jsonMsg(c, I18nWeb(c, "pages.settings.security.twoFactor"), err)
		return
	}
	if !form.Enable && isRepresentative(user) && user.TwoFactorRequired {
		jsonMsg(c, I18nWeb(c, "pages.settings.security.twoFactor"), errors.New(I18nWeb(c, "pages.accountSecurity.required")))
		return
	}
	if form.Enable && user.TwoFactorEnable {
		// A live cookie cannot replace the existing authenticator with a newly
		// generated secret. Disable using the current authenticator first.
		if form.Token != "" && form.Token != user.TwoFactorToken {
			jsonMsg(c, I18nWeb(c, "pages.settings.security.twoFactor"), errors.New(I18nWeb(c, "pages.settings.security.twoFactorModalRemoveStep")))
			return
		}
		form.Token = user.TwoFactorToken
	} else if form.Enable {
		verified, err := a.userService.CheckUser(user.Username, form.Password, "")
		if err != nil || verified == nil {
			jsonMsg(c, I18nWeb(c, "pages.settings.security.twoFactor"), errors.New(I18nWeb(c, "pages.settings.toasts.originalUserPassIncorrect")))
			return
		}
	}
	if form.Enable {
		// Verify against the SUBMITTED secret before storing it. Enrolment used to be
		// checked in the browser only, so a mistyped code, a clock-skewed phone, or a
		// tampered request could enable 2FA with a secret the admin cannot produce
		// codes for, locking them out of their own account permanently.
		if !service.VerifyTOTPCode(form.Token, form.Code) {
			jsonMsg(c, I18nWeb(c, "pages.settings.security.twoFactor"),
				errors.New("that code does not match the secret; check your authenticator and try again"))
			return
		}
	} else if user.TwoFactorEnable {
		// Turning it off needs the authenticator, not just a live session. The secret
		// is never sent to the browser, so only the server can check this.
		if !service.VerifyTOTPCode(user.TwoFactorToken, form.Code) {
			jsonMsg(c, I18nWeb(c, "pages.settings.security.twoFactor"),
				errors.New("that code does not match; use your authenticator, or change your password to clear two-factor"))
			return
		}
	}
	if err := a.userService.SetTwoFactor(user.Id, form.Enable, form.Token); err != nil {
		jsonMsg(c, I18nWeb(c, "pages.settings.security.twoFactor"), err)
		return
	}
	var fresh model.User
	if err := database.GetDB().First(&fresh, user.Id).Error; err != nil {
		jsonMsg(c, I18nWeb(c, "pages.settings.security.twoFactor"), err)
		return
	}
	session.SetLoginUser(c, &fresh)
	if err := sessions.Default(c).Save(); err != nil {
		jsonMsg(c, I18nWeb(c, "pages.settings.security.twoFactor"), err)
		return
	}
	jsonMsg(c, I18nWeb(c, "pages.settings.security.twoFactor"), nil)
}

func (a *SettingController) telegramManagerProfile(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	profile, err := (&service.Tgbot{}).TelegramManagerProfile(session.GetLoginUser(c))
	jsonObj(c, profile, err)
}

func (a *SettingController) saveTelegramManagerBrand(c *gin.Context) {
	var brand service.TelegramManagerBrand
	if err := c.ShouldBind(&brand); err != nil {
		jsonMsg(c, "", err)
		return
	}
	actor := session.GetLoginUser(c)
	bot := &service.Tgbot{}
	if err := bot.SaveTelegramManagerBrand(actor, brand); err != nil {
		jsonMsg(c, "", err)
		return
	}
	profile, err := bot.TelegramManagerProfile(actor)
	jsonObj(c, profile, err)
}

func (a *SettingController) telegramManagerLink(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	link, err := (&service.Tgbot{}).GenerateTelegramManagerLink(c.Request.Context(), session.GetLoginUser(c))
	jsonObj(c, link, err)
}

func (a *SettingController) disconnectTelegramManager(c *gin.Context) {
	jsonMsg(c, "", (&service.Tgbot{}).DisconnectTelegramManager(session.GetLoginUser(c)))
}

func (a *SettingController) listTelegramFeatures(c *gin.Context) {
	type row struct {
		ID       int    `json:"id"`
		Username string `json:"username"`
		Features uint32 `json:"features"`
	}
	var rows []row
	err := database.GetDB().Table("users AS u").Select("u.id,u.username,COALESCE(m.features,0) AS features").
		Joins("LEFT JOIN telegram_managers m ON m.user_id=u.id").Where("NOT u.is_panel_owner").Order("u.username").Scan(&rows).Error
	jsonObj(c, rows, err)
}

func (a *SettingController) updateTelegramFeatures(c *gin.Context) {
	var input struct {
		UserID   int    `json:"userId" form:"userId" binding:"required,gt=0"`
		Features uint32 `json:"features" form:"features"`
	}
	if err := c.ShouldBind(&input); err != nil {
		jsonMsg(c, "", err)
		return
	}
	jsonMsg(c, "", service.SaveTelegramManagerFeatures(database.GetDB(), session.GetLoginUser(c), input.UserID, input.Features))
}
