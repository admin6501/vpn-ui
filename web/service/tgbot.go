package service

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"math/big"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mhsanaei/3x-ui/v2/config"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"github.com/mhsanaei/3x-ui/v2/logger"
	"github.com/mhsanaei/3x-ui/v2/util/common"
	"github.com/mhsanaei/3x-ui/v2/web/global"
	"github.com/mhsanaei/3x-ui/v2/web/locale"
	"github.com/mhsanaei/3x-ui/v2/web/websocket"
	"github.com/mhsanaei/3x-ui/v2/xray"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/valyala/fasthttp"
	socksproxy "golang.org/x/net/proxy"
)

var (
	bot *telego.Bot

	// botCancel stores the function to cancel the context, stopping Long Polling gracefully.
	botCancel context.CancelFunc
	botRunCtx context.Context
	// tgBotMutex protects concurrent access to botCancel variable
	tgBotMutex sync.Mutex
	// botWG waits for the OnReceive Long Polling goroutine to finish.
	botWG sync.WaitGroup

	botHandler  *th.BotHandler
	adminIds    []int64
	isRunning   bool
	hostname    string
	hashStorage *global.HashStorage

	// Performance improvements

	// Simple cache for frequently accessed data
	statusCache struct {
		data      *Status
		timestamp time.Time
		mutex     sync.RWMutex
	}

	serverStatsCache struct {
		data      string
		timestamp time.Time
		mutex     sync.RWMutex
	}
)

type telegramUserSelection struct {
	requestID int32
	email     string
}

type telegramClientDraft struct {
	groupIDs []int
	model.Client
	token               string
	trojanPassword      string
	shadowsocksPassword string
}

// LoginStatus represents the result of a login attempt.
type LoginStatus byte

// Login status constants
const (
	LoginSuccess        LoginStatus = 1        // Login was successful
	LoginFail           LoginStatus = 0        // Login failed
	EmptyTelegramUserID             = int64(0) // Default value for empty Telegram user ID
)

// Tgbot provides business logic for Telegram bot integration.
// It handles bot commands, user interactions, and status reporting via Telegram.
type Tgbot struct {
	inboundService InboundService
	settingService SettingService
	serverService  ServerService
	xrayService    XrayService
	lastStatus     *Status
	draft          *telegramClientDraft
	userStates     map[int64]string
	userSelections map[int64]telegramUserSelection
}

// NewTgbot creates a new Tgbot instance.
func (t *Tgbot) NewTgbot() *Tgbot {
	return new(Tgbot)
}

// I18nBot retrieves a localized message for the bot interface.
func (t *Tgbot) I18nBot(name string, params ...string) string {
	return locale.I18n(locale.Bot, name, params...)
}

// GetHashStorage returns the hash storage instance for callback queries.
func (t *Tgbot) GetHashStorage() *global.HashStorage {
	return hashStorage
}

// getCachedStatus returns cached server status if it's fresh enough (less than 5 seconds old)
func (t *Tgbot) getCachedStatus() (*Status, bool) {
	statusCache.mutex.RLock()
	defer statusCache.mutex.RUnlock()

	if statusCache.data != nil && time.Since(statusCache.timestamp) < 5*time.Second {
		return statusCache.data, true
	}
	return nil, false
}

// setCachedStatus updates the status cache
func (t *Tgbot) setCachedStatus(status *Status) {
	statusCache.mutex.Lock()
	defer statusCache.mutex.Unlock()

	statusCache.data = status
	statusCache.timestamp = time.Now()
}

// getCachedServerStats returns cached server stats if it's fresh enough (less than 10 seconds old)
func (t *Tgbot) getCachedServerStats() (string, bool) {
	serverStatsCache.mutex.RLock()
	defer serverStatsCache.mutex.RUnlock()

	if serverStatsCache.data != "" && time.Since(serverStatsCache.timestamp) < 10*time.Second {
		return serverStatsCache.data, true
	}
	return "", false
}

// setCachedServerStats updates the server stats cache
func (t *Tgbot) setCachedServerStats(stats string) {
	serverStatsCache.mutex.Lock()
	defer serverStatsCache.mutex.Unlock()

	serverStatsCache.data = stats
	serverStatsCache.timestamp = time.Now()
}

// Start initializes and starts the Telegram bot with the provided translation files.
func (t *Tgbot) Start(i18nFS embed.FS) error {
	StopBot()
	// Initialize localizer
	err := locale.InitLocalizer(i18nFS, &t.settingService)
	if err != nil {
		return err
	}

	// Initialize hash storage to store callback queries
	hashStorage = global.NewHashStorage(20 * time.Minute)

	t.SetHostname()

	// Get Telegram bot token
	tgBotToken, err := t.settingService.GetTgBotToken()
	if err != nil || tgBotToken == "" {
		logger.Warning("Failed to get Telegram bot token:", err)
		return err
	}

	// Get Telegram bot chat ID(s)
	tgBotID, err := t.settingService.GetTgBotChatId()
	if err != nil {
		logger.Warning("Failed to get Telegram bot chat ID:", err)
		return err
	}

	parsedAdminIds := make([]int64, 0)
	// Parse admin IDs from comma-separated string
	if tgBotID != "" {
		for _, adminID := range strings.Split(tgBotID, ",") {
			id, err := strconv.ParseInt(adminID, 10, 64)
			if err != nil {
				logger.Warning("Failed to parse admin ID from Telegram bot chat ID:", err)
				return err
			}
			parsedAdminIds = append(parsedAdminIds, int64(id))
		}
	}
	tgBotMutex.Lock()
	adminIds = parsedAdminIds
	tgBotMutex.Unlock()

	// Get Telegram bot proxy URL
	tgBotProxy, err := t.settingService.GetTgBotProxy()
	if err != nil {
		logger.Warning("Failed to get Telegram bot proxy URL:", err)
	}

	// Get Telegram bot API server URL
	tgBotAPIServer, err := t.settingService.GetTgBotAPIServer()
	if err != nil {
		logger.Warning("Failed to get Telegram bot API server URL:", err)
	}

	// Create new Telegram bot instance
	newBot, err := t.NewBot(tgBotToken, tgBotProxy, tgBotAPIServer)
	if err != nil {
		logger.Error("Failed to initialize Telegram bot API:", err)
		return err
	}

	tgBotMutex.Lock()
	bot = newBot
	tgBotMutex.Unlock()
	t.trySetBotCommands(newBot)

	// Start receiving Telegram bot messages
	tgBotMutex.Lock()
	alreadyRunning := isRunning || botCancel != nil
	tgBotMutex.Unlock()
	if !alreadyRunning {
		logger.Info("Telegram bot receiver started")
		t.OnReceive()
	}

	return nil
}

func (t *Tgbot) trySetBotCommands(bot *telego.Bot) {
	defer func() {
		if r := recover(); r != nil {
			logger.Warning("Failed to register bot commands (Telegram may be rate-limiting); bot will continue without them:", r)
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err := bot.SetMyCommands(ctx, &telego.SetMyCommandsParams{
		Commands: []telego.BotCommand{
			{Command: "start", Description: t.I18nBot("tgbot.commands.startDesc")},
		},
	})
	if err != nil {
		logger.Warning("Failed to set bot commands:", err)
	}
}

// createRobustFastHTTPClient creates a fasthttp.Client with proper connection handling
func (t *Tgbot) createRobustFastHTTPClient(proxyURL *url.URL) (*fasthttp.Client, error) {
	client := &fasthttp.Client{
		// Connection timeouts
		ReadTimeout:                   30 * time.Second,
		WriteTimeout:                  30 * time.Second,
		MaxIdleConnDuration:           60 * time.Second,
		MaxConnDuration:               0, // unlimited, but controlled by MaxIdleConnDuration
		MaxIdemponentCallAttempts:     3,
		ReadBufferSize:                4096,
		WriteBufferSize:               4096,
		MaxConnsPerHost:               100,
		MaxConnWaitTimeout:            10 * time.Second,
		DisableHeaderNamesNormalizing: false,
		DisablePathNormalizing:        false,
		// Retry on connection errors
		RetryIf: func(request *fasthttp.Request) bool {
			// Retry on connection errors for GET requests
			return request.Header.IsGet()
		},
	}

	// Set proxy if provided
	if proxyURL != nil {
		dialer, err := socksproxy.FromURL(proxyURL, &net.Dialer{})
		if err != nil {
			return nil, err
		}
		socksDialer, ok := dialer.(socksproxy.ContextDialer)
		if !ok {
			return nil, errors.New("Telegram SOCKS5 proxy does not support timeouts")
		}
		client.DialTimeout = func(address string, timeout time.Duration) (net.Conn, error) {
			if timeout <= 0 {
				timeout = 10 * time.Second
			}
			ctx, cancel := context.WithTimeout(context.Background(), timeout)
			defer cancel()
			return socksDialer.DialContext(ctx, "tcp", address)
		}
	}

	return client, nil
}

// NewBot creates a new Telegram bot instance with optional proxy and API server settings.
func (t *Tgbot) NewBot(token string, proxyUrl string, apiServerUrl string) (*telego.Bot, error) {
	if strings.HasPrefix(proxyUrl, telegramOutboundPrefix) {
		if _, err := telegramOutboundTag(proxyUrl); err != nil {
			return nil, err
		}
		var err error
		proxyUrl, err = telegramBridgeURL()
		if err != nil {
			return nil, err
		}
	}
	var proxyURL *url.URL
	if proxyUrl != "" {
		var err error
		proxyURL, err = url.Parse(proxyUrl)
		if err != nil || proxyURL.Scheme != "socks5" || proxyURL.Hostname() == "" || proxyURL.Port() == "" {
			return nil, errors.New("invalid Telegram SOCKS5 proxy URL")
		}
	}

	// Validate API server URL if provided
	if apiServerUrl != "" {
		if !strings.HasPrefix(apiServerUrl, "http") {
			logger.Warning("Invalid http(s) URL for API server, using default")
			apiServerUrl = ""
		} else {
			_, err := url.Parse(apiServerUrl)
			if err != nil {
				logger.Warningf("Can't parse API server URL, using default: %v", err)
				apiServerUrl = ""
			}
		}
	}

	// Create robust fasthttp client
	client, err := t.createRobustFastHTTPClient(proxyURL)
	if err != nil {
		return nil, err
	}

	// Build bot options
	var options []telego.BotOption
	options = append(options, telego.WithFastHTTPClient(client))

	if apiServerUrl != "" {
		options = append(options, telego.WithAPIServer(apiServerUrl))
	}

	return telego.NewBot(token, options...)
}

// IsRunning checks if the Telegram bot is currently running.
func (t *Tgbot) IsRunning() bool {
	tgBotMutex.Lock()
	defer tgBotMutex.Unlock()
	return isRunning
}

// SetHostname sets the hostname for the bot.
func (t *Tgbot) SetHostname() {
	host, err := os.Hostname()
	if err != nil {
		logger.Error("get hostname error:", err)
		hostname = ""
		return
	}
	hostname = host
}

// Stop safely stops the Telegram bot's Long Polling operation.
// This method now calls the global StopBot function and cleans up other resources.
func (t *Tgbot) Stop() {
	StopBot()
	logger.Info("Stop Telegram receiver ...")
	tgBotMutex.Lock()
	adminIds = nil
	tgBotMutex.Unlock()
}

// StopBot safely stops the Telegram bot's Long Polling operation by cancelling its context.
// This is the global function called from main.go's signal handler and t.Stop().
func StopBot() {
	// Don't hold the mutex while cancelling/waiting.
	tgBotMutex.Lock()
	cancel := botCancel
	botCancel = nil
	handler := botHandler
	botHandler = nil
	botRunCtx = nil
	isRunning = false
	tgBotMutex.Unlock()

	// Cancel polling before waiting for active handlers: reload must not wait
	// indefinitely while an old handler still depends on the receiver context.
	if cancel != nil {
		cancel()
	}
	if handler != nil {
		ctx, stopCancel := context.WithTimeout(context.Background(), 5*time.Second)
		if err := handler.StopWithContext(ctx); err != nil {
			logger.Warning("Telegram handler shutdown:", err)
		}
		stopCancel()
	}
	if cancel != nil {
		botWG.Wait()
		logger.Info("Telegram bot successfully stopped.")
	}
}

// encodeQuery encodes the query string if it's longer than 64 characters.
func (t *Tgbot) encodeQuery(query string) string {
	// NOTE: we only need to hash for more than 64 chars
	if len(query) <= 64 {
		return query
	}

	return hashStorage.SaveHash(query)
}

// decodeQuery decodes a hashed query string back to its original form.
func (t *Tgbot) decodeQuery(query string) (string, error) {
	if !hashStorage.IsMD5(query) {
		return query, nil
	}

	decoded, exists := hashStorage.GetValue(query)
	if !exists {
		return "", common.NewError("hash not found in storage!")
	}

	return decoded, nil
}

// OnReceive starts the message receiving loop for the Telegram bot.
func (t *Tgbot) OnReceive() {
	params := telego.GetUpdatesParams{
		Timeout: 20, // Reduced timeout to detect connection issues faster
	}
	// Strict singleton: never start a second long-polling loop.
	tgBotMutex.Lock()
	if botCancel != nil || isRunning {
		tgBotMutex.Unlock()
		logger.Warning("TgBot OnReceive called while already running; ignoring.")
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	botCancel = cancel
	botRunCtx = ctx
	receiverBot := bot
	isRunning = true
	// Add to WaitGroup before releasing the lock so StopBot() can't return
	// before this receiver goroutine is accounted for.
	botWG.Add(1)
	tgBotMutex.Unlock()

	// Get updates channel using the context with shorter timeout for better error recovery
	updates, err := receiverBot.UpdatesViaLongPolling(ctx, &params)
	if err != nil {
		cancel()
		tgBotMutex.Lock()
		botCancel = nil
		botRunCtx = nil
		isRunning = false
		tgBotMutex.Unlock()
		botWG.Done()
		logger.Error("Telegram polling failed:", err)
		return
	}
	receiveCtx := ctx
	go func() {
		defer botWG.Done()
		defer func() {
			tgBotMutex.Lock()
			if botRunCtx == ctx {
				botCancel = nil
				botRunCtx = nil
				botHandler = nil
				isRunning = false
			}
			tgBotMutex.Unlock()
		}()
		if ctx.Err() != nil {
			return
		}
		h, err := th.NewBotHandler(receiverBot, updates)
		if err != nil {
			cancel()
			logger.Error("Telegram handler initialization failed:", err)
			return
		}
		tgBotMutex.Lock()
		if ctx.Err() != nil {
			tgBotMutex.Unlock()
			return
		}
		botHandler = h
		tgBotMutex.Unlock()

		h.HandleMessage(func(_ *th.Context, message telego.Message) error {
			if receiveCtx.Err() == nil && message.From != nil && message.Chat.Type == "private" && message.Chat.ID == message.From.ID {
				t.answerCommand(&message, message.Chat.ID, checkAdmin(message.From.ID))
			}
			return nil
		}, th.AnyCommand())

		h.HandleCallbackQuery(func(_ *th.Context, query telego.CallbackQuery) error {
			chat := query.Message.GetChat()
			if receiveCtx.Err() == nil && chat.Type == "private" && chat.ID == query.From.ID {
				t.sendCallbackAnswerTgBot(query.ID, "")
				switch query.Data {
				case telegramMainMenu:
					t.SendAnswer(chat.ID, t.I18nBot("tgbot.commands.pleaseChoose"), checkAdmin(chat.ID))
				case "vpnui_client_usage":
					t.sendLinkedTelegramAccounts(chat.ID, "")
				case "vpnui_backup":
					if checkAdmin(chat.ID) {
						t.sendBackup(chat.ID)
					}
				default:
					if key, ok := strings.CutPrefix(query.Data, "vpnui_usage:"); ok {
						t.sendLinkedTelegramAccounts(chat.ID, key)
					}
				}
			}
			return nil
		}, th.AnyCallbackQueryWithMessage())

		h.Start()
	}()
}

func (t *Tgbot) answerCommand(message *telego.Message, chatId int64, isAdmin bool) {
	command, _, _ := tu.ParseCommand(message.Text)
	if command == "start" {
		t.SendAnswer(chatId, t.I18nBot("tgbot.commands.start", "Firstname=="+html.EscapeString(message.From.FirstName))+"\n\n"+t.I18nBot("tgbot.commands.pleaseChoose"), isAdmin)
	} else {
		t.SendAnswer(chatId, t.I18nBot("tgbot.commands.pleaseChoose"), isAdmin)
	}
}

func (t *Tgbot) randomLowerAndNum(length int) string {
	charset := "abcdefghijklmnopqrstuvwxyz0123456789"
	bytes := make([]byte, length)
	for i := range bytes {
		randomIndex, _ := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		bytes[i] = charset[randomIndex.Int64()]
	}
	return string(bytes)
}

// randomShadowSocksPassword generates a random password for Shadowsocks.
func (t *Tgbot) randomShadowSocksPassword() string {
	array := make([]byte, 32)
	_, err := rand.Read(array)
	if err != nil {
		return t.randomLowerAndNum(32)
	}
	return base64.StdEncoding.EncodeToString(array)
}

func isTelegramClientCallback(action string) bool {
	switch action {
	case "client_traffic", "client_commands", "client_sub_links", "client_individual_links", "client_qr_links":
		return true
	default:
		return false
	}
}

func (t *Tgbot) canAccessTelegramClient(telegramID int64, email string) bool {
	if telegramID <= 0 {
		return false
	}
	account, err := (&AccountService{}).GetAccountByEmail(email)
	if err != nil {
		return false
	}
	if account != nil {
		return account.TgID == telegramID
	}
	accounts, err := t.telegramReportAccounts()
	return err == nil && slices.ContainsFunc(accounts, func(account telegramReportAccount) bool {
		return accountKey(account.traffic.Email) == accountKey(email) && account.telegramID == telegramID
	})
}

// Keep spaces in an account name while reading numeric keypad arguments from the right.
func telegramNumericCallback(query string, maxArgs int) []string {
	action, rest, _ := strings.Cut(query, " ")
	if email, suffix, ok := strings.Cut(rest, "\t"); ok {
		return append([]string{action, email}, strings.Fields(suffix)...)
	}
	args := make([]string, 0, maxArgs+2)
	for len(args) < maxArgs {
		index := strings.LastIndexByte(rest, ' ')
		if index < 0 {
			break
		}
		if _, err := strconv.Atoi(rest[index+1:]); err != nil {
			break
		}
		args = append(args, rest[index+1:])
		rest = rest[:index]
	}
	slices.Reverse(args)
	return append([]string{action, rest}, args...)
}

func (t *Tgbot) BuildInboundClientDataMessage(inbound_remark string, protocol model.Protocol) (string, error) {
	var message string

	currentTime := time.Now()
	timestampMillis := currentTime.UnixNano() / int64(time.Millisecond)

	expiryTime := ""
	diff := t.draft.ExpiryTime/1000 - timestampMillis
	if t.draft.ExpiryTime == 0 {
		expiryTime = t.I18nBot("tgbot.unlimited")
	} else if diff > 172800 {
		expiryTime = time.Unix((t.draft.ExpiryTime / 1000), 0).Format("2006-01-02 15:04:05")
	} else if t.draft.ExpiryTime < 0 {
		expiryTime = fmt.Sprintf("%d %s", t.draft.ExpiryTime/-86400000, t.I18nBot("tgbot.days"))
	} else {
		expiryTime = fmt.Sprintf("%d %s", diff/3600, t.I18nBot("tgbot.hours"))
	}

	traffic_value := ""
	if t.draft.TotalGB == 0 {
		traffic_value = "♾️ Unlimited(Reset)"
	} else {
		traffic_value = common.FormatTraffic(t.draft.TotalGB)
	}

	ip_limit := ""
	if t.draft.LimitIP == 0 {
		ip_limit = "♾️ Unlimited(Reset)"
	} else {
		ip_limit = fmt.Sprint(t.draft.LimitIP)
	}

	switch protocol {
	case model.VMESS, model.VLESS:
		message = t.I18nBot("tgbot.messages.inbound_client_data_id", "InboundRemark=="+html.EscapeString(inbound_remark), "ClientId=="+html.EscapeString(t.draft.ID), "ClientEmail=="+html.EscapeString(t.draft.Email), "ClientTraffic=="+traffic_value, "ClientExp=="+expiryTime, "IpLimit=="+ip_limit, "ClientComment=="+html.EscapeString(t.draft.Comment))

	case model.Trojan:
		message = t.I18nBot("tgbot.messages.inbound_client_data_pass", "InboundRemark=="+html.EscapeString(inbound_remark), "ClientPass=="+html.EscapeString(t.draft.trojanPassword), "ClientEmail=="+html.EscapeString(t.draft.Email), "ClientTraffic=="+traffic_value, "ClientExp=="+expiryTime, "IpLimit=="+ip_limit, "ClientComment=="+html.EscapeString(t.draft.Comment))

	case model.Shadowsocks:
		message = t.I18nBot("tgbot.messages.inbound_client_data_pass", "InboundRemark=="+html.EscapeString(inbound_remark), "ClientPass=="+html.EscapeString(t.draft.shadowsocksPassword), "ClientEmail=="+html.EscapeString(t.draft.Email), "ClientTraffic=="+traffic_value, "ClientExp=="+expiryTime, "IpLimit=="+ip_limit, "ClientComment=="+html.EscapeString(t.draft.Comment))

	default:
		return "", errors.New("unknown protocol")
	}

	return message, nil
}

// BuildJSONForProtocol builds a JSON string for the given protocol with client data.
func (t *Tgbot) BuildJSONForProtocol(protocol model.Protocol) (string, error) {
	client := t.draft.Client
	switch protocol {
	case model.VMESS, model.VLESS:
	case model.Trojan:
		client.ID, client.Password = "", t.draft.trojanPassword
	case model.Shadowsocks:
		client.ID, client.Password = "", t.draft.shadowsocksPassword
	default:
		return "", errors.New("unknown protocol")
	}
	data, err := json.Marshal(struct {
		Clients []model.Client `json:"clients"`
	}{Clients: []model.Client{client}})
	return string(data), err
}

// SubmitAddClient submits the client addition request to the inbound service.
func (t *Tgbot) SubmitAddClient() (bool, error) {
	if t.draft == nil || len(t.draft.groupIDs) == 0 {
		return false, errors.New(t.I18nBot("tgbot.commands.pleaseChoose"))
	}
	touched, err := t.createGroupedTelegramAccount()
	if err != nil {
		return false, err
	}
	t.draft.groupIDs = nil
	t.refreshTelegramMemberships(touched)
	return len(touched) != 0, nil
}

func (t *Tgbot) notifyPanelClientChange(needRestart bool) {
	if needRestart {
		t.xrayService.SetToNeedRestart()
	}
	websocket.BroadcastInvalidate(websocket.MessageTypeInbounds)
}

// checkAdmin checks if the given Telegram ID is an admin.
func checkAdmin(tgId int64) bool {
	for _, adminId := range adminIds {
		if adminId == tgId {
			return true
		}
	}
	return false
}

const telegramMainMenu = "main_menu"

func (t *Tgbot) withMainMenu(keyboard *telego.InlineKeyboardMarkup) *telego.InlineKeyboardMarkup {
	var rows [][]telego.InlineKeyboardButton
	if keyboard != nil {
		for _, current := range keyboard.InlineKeyboard {
			row := slices.Clone(current)
			if t.draft != nil {
				for i := range row {
					action, err := t.decodeQuery(row[i].CallbackData)
					if err == nil && strings.HasPrefix(action, "add_client_") {
						row[i].CallbackData = t.encodeQuery("draft:" + t.draft.token + ":" + row[i].CallbackData)
					}
				}
			}
			rows = append(rows, row)
		}
	}
	return tu.InlineKeyboard(append(rows, tu.InlineKeyboardRow(
		tu.InlineKeyboardButton(t.I18nBot("tgbot.buttons.mainMenu")).WithCallbackData(telegramMainMenu),
	))...)
}

// SendAnswer sends the main menu for the current user.
func (t *Tgbot) SendAnswer(chatId int64, msg string, isAdmin bool) {
	rows := [][]telego.InlineKeyboardButton{
		tu.InlineKeyboardRow(tu.InlineKeyboardButton(t.I18nBot("tgbot.buttons.clientUsage")).WithCallbackData("vpnui_client_usage")),
	}
	if isAdmin {
		rows = append(rows, tu.InlineKeyboardRow(tu.InlineKeyboardButton(t.I18nBot("tgbot.buttons.dbBackup")).WithCallbackData("vpnui_backup")))
	}
	t.sendTelegramMessage(chatId, msg, tu.InlineKeyboard(rows...))

}

// SendMsgToTgbot sends a message to the Telegram bot with optional reply markup.
func (t *Tgbot) SendMsgToTgbot(chatId int64, msg string, replyMarkup ...telego.ReplyMarkup) {
	tgBotMutex.Lock()
	running, client := isRunning, bot
	tgBotMutex.Unlock()
	if !running || client == nil {
		return
	}

	if msg == "" {
		logger.Info("[tgbot] message is empty!")
		return
	}

	var allMessages []string
	limit := 2000

	// paging message if it is big
	if len(msg) > limit {
		messages := strings.Split(msg, "\r\n\r\n")
		lastIndex := -1

		for _, message := range messages {
			if (len(allMessages) == 0) || (len(allMessages[lastIndex])+len(message) > limit) {
				allMessages = append(allMessages, message)
				lastIndex++
			} else {
				allMessages[lastIndex] += "\r\n\r\n" + message
			}
		}
		if strings.TrimSpace(allMessages[len(allMessages)-1]) == "" {
			allMessages = allMessages[:len(allMessages)-1]
		}
	} else {
		allMessages = append(allMessages, msg)
	}
	for n, message := range allMessages {
		params := telego.SendMessageParams{
			ChatID:    tu.ID(chatId),
			Text:      message,
			ParseMode: "HTML",
		}
		// only add replyMarkup to last message
		if n == len(allMessages)-1 {
			if len(replyMarkup) > 0 {
				params.ReplyMarkup = replyMarkup[0]
			}
			if keyboard, ok := params.ReplyMarkup.(*telego.InlineKeyboardMarkup); ok || (params.ReplyMarkup == nil && t.userStates != nil) {
				params.ReplyMarkup = t.withMainMenu(keyboard)
			}
		}

		// Retry logic with exponential backoff for connection errors
		maxRetries := 3
		for attempt := range maxRetries {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			_, err := client.SendMessage(ctx, &params)
			cancel()

			if err == nil {
				break // Success
			}

			// Check if error is a connection error
			errStr := err.Error()
			isConnectionError := strings.Contains(errStr, "connection") ||
				strings.Contains(errStr, "timeout") ||
				strings.Contains(errStr, "closed")

			if isConnectionError && attempt < maxRetries-1 {
				// Exponential backoff: 1s, 2s, 4s
				backoff := time.Duration(1<<uint(attempt)) * time.Second
				logger.Warningf("Connection error sending telegram message (attempt %d/%d), retrying in %v: %v",
					attempt+1, maxRetries, backoff, err)
				time.Sleep(backoff)
			} else {
				logger.Warning("Error sending telegram message:", err)
				break
			}
		}

		// Reduced delay to improve performance (only needed for rate limiting)
		if n < len(allMessages)-1 { // Only delay between messages, not after the last one
			time.Sleep(100 * time.Millisecond)
		}
	}
}

type telegramSubscriptionURLs struct {
	page, json, clash string
}

// SendMsgToTgbotAdmins sends a message to all admin Telegram chats.
func (t *Tgbot) SendMsgToTgbotAdmins(msg string, replyMarkup ...telego.ReplyMarkup) {
	if len(replyMarkup) > 0 {
		for _, adminId := range adminIds {
			t.SendMsgToTgbot(adminId, msg, replyMarkup[0])
		}
	} else {
		for _, adminId := range adminIds {
			t.SendMsgToTgbot(adminId, msg)
		}
	}
}

// SendReport sends the scheduled database backup to admin chats.
func (t *Tgbot) SendReport() {
	backupEnable, err := t.settingService.GetTgBotBackup()
	if err == nil && backupEnable {
		t.SendBackupToAdmins()
	}
}

// SendBackupToAdmins sends a database backup to admin chats.
func (t *Tgbot) SendBackupToAdmins() {
	if !t.IsRunning() {
		return
	}
	for i, adminId := range adminIds {
		t.sendBackup(int64(adminId))
		// Add delay between sends to avoid Telegram rate limits
		if i < len(adminIds)-1 {
			time.Sleep(1 * time.Second)
		}
	}
}

// UserLoginNotify sends a notification about user login attempts to admins.
func (t *Tgbot) UserLoginNotify(username string, ip string, time string, status LoginStatus) {
	if !t.IsRunning() {
		return
	}

	if username == "" || ip == "" || time == "" {
		logger.Warning("UserLoginNotify failed, invalid info!")
		return
	}

	loginNotifyEnabled, err := t.settingService.GetTgBotLoginNotify()
	if err != nil || !loginNotifyEnabled {
		return
	}

	msg := ""
	switch status {
	case LoginSuccess:
		msg += t.I18nBot("tgbot.messages.loginSuccess")
		msg += t.I18nBot("tgbot.messages.hostname", "Hostname=="+hostname)
	case LoginFail:
		msg += t.I18nBot("tgbot.messages.loginFailed")
		msg += t.I18nBot("tgbot.messages.hostname", "Hostname=="+hostname)
	}
	msg += t.I18nBot("tgbot.messages.username", "Username=="+username)
	msg += t.I18nBot("tgbot.messages.ip", "IP=="+ip)
	msg += t.I18nBot("tgbot.messages.time", "Time=="+time)
	t.SendMsgToTgbotAdmins(msg)
}

// clientInfoMsg formats client information message based on traffic and flags.
func (t *Tgbot) clientInfoMsg(
	traffic *xray.ClientTraffic,
	printEnabled bool,
	printOnline bool,
	printActive bool,
	printDate bool,
	printTraffic bool,
	printRefreshed bool,
) string {
	now := time.Now().Unix()
	expiryTime := ""
	flag := false
	diff := traffic.ExpiryTime/1000 - now
	if traffic.ExpiryTime == 0 {
		expiryTime = t.I18nBot("tgbot.unlimited")
	} else if traffic.ExpiryTime < 0 {
		expiryTime = fmt.Sprintf("%d %s", traffic.ExpiryTime/-86400000, t.I18nBot("tgbot.days"))
		flag = true
	} else if diff > 172800 || diff <= 0 || !traffic.Enable {
		expiryTime = time.Unix((traffic.ExpiryTime / 1000), 0).Format("2006-01-02 15:04:05")
		if diff > 0 {
			days := diff / 86400
			hours := (diff % 86400) / 3600
			minutes := (diff % 3600) / 60
			remainingTime := ""
			if days > 0 {
				remainingTime += fmt.Sprintf("%d %s ", days, t.I18nBot("tgbot.days"))
			}
			if hours > 0 {
				remainingTime += fmt.Sprintf("%d %s ", hours, t.I18nBot("tgbot.hours"))
			}
			if minutes > 0 {
				remainingTime += fmt.Sprintf("%d %s", minutes, t.I18nBot("tgbot.minutes"))
			}
			expiryTime += fmt.Sprintf(" (%s)", remainingTime)
		}
	} else {
		expiryTime = fmt.Sprintf("%d %s", diff/3600, t.I18nBot("tgbot.hours"))
		flag = true
	}

	total := ""
	if traffic.Total == 0 {
		total = t.I18nBot("tgbot.unlimited")
	} else {
		total = common.FormatTraffic((traffic.Total))
	}

	active := ""
	if traffic.Enable {
		active = t.I18nBot("tgbot.messages.yes")
	} else {
		active = t.I18nBot("tgbot.messages.no")
	}

	status := t.I18nBot("tgbot.offline")
	isOnline := false
	if printOnline {
		isOnline = slices.ContainsFunc(t.inboundService.GetOnlineClients(), func(email string) bool {
			return accountKey(email) == accountKey(traffic.Email)
		})
		if isOnline {
			status = t.I18nBot("tgbot.online")
		}
	}

	output := ""
	output += t.I18nBot("tgbot.messages.email", "Email=="+html.EscapeString(traffic.Email))
	if printEnabled {
		enabled := ""
		isEnabled, err := t.inboundService.checkIsEnabledByEmail(traffic.Email)
		if err != nil {
			logger.Warning(err)
			enabled = t.I18nBot("tgbot.wentWrong")
		} else if isEnabled {
			enabled = t.I18nBot("tgbot.messages.yes")
		} else {
			enabled = t.I18nBot("tgbot.messages.no")
		}

		output += t.I18nBot("tgbot.messages.enabled", "Enable=="+enabled)
	}
	if printOnline {
		output += t.I18nBot("tgbot.messages.online", "Status=="+status)
		if !isOnline && traffic.LastOnline > 0 {
			output += t.I18nBot("tgbot.messages.lastOnline", "Time=="+time.UnixMilli(traffic.LastOnline).Format("2006-01-02 15:04:05"))
		}
	}
	if printActive {
		output += t.I18nBot("tgbot.messages.active", "Enable=="+active)
	}
	if printDate {
		if flag {
			output += t.I18nBot("tgbot.messages.expireIn", "Time=="+expiryTime)
		} else {
			output += t.I18nBot("tgbot.messages.expire", "Time=="+expiryTime)
		}
	}
	if printTraffic {
		output += t.I18nBot("tgbot.messages.upload", "Upload=="+common.FormatTraffic(traffic.Up))
		output += t.I18nBot("tgbot.messages.download", "Download=="+common.FormatTraffic(traffic.Down))
		output += t.I18nBot("tgbot.messages.total", "UpDown=="+common.FormatTraffic((traffic.Up+traffic.Down)), "Total=="+total)
	}
	if printRefreshed {
		output += t.I18nBot("tgbot.messages.refreshedOn", "Time=="+time.Now().Format("2006-01-02 15:04:05"))
	}

	return output
}

// sendBackup sends a backup of the database and configuration files.
func (t *Tgbot) sendBackup(chatId int64) {
	output := t.I18nBot("tgbot.messages.backupTime", "Time=="+time.Now().Format("2006-01-02 15:04:05"))
	t.SendMsgToTgbot(chatId, output)

	tgBotMutex.Lock()
	client := bot
	tgBotMutex.Unlock()
	if client == nil {
		return
	}

	send := func(data []byte, name string) error {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, err := client.SendDocument(ctx, tu.Document(tu.ID(chatId), tu.FileFromBytes(data, name)))
		return err
	}
	db, err := t.serverService.GetDb()
	if err == nil {
		err = send(db, filepath.Base(config.GetDBPath()))
	}
	if err != nil {
		logger.Error("Telegram database backup:", err)
		t.SendMsgToTgbot(chatId, t.I18nBot("tgbot.answers.errorOperation"))
	}

	xrayConfig, err := t.serverService.GetConfigJson()
	if err == nil {
		var data []byte
		data, err = json.MarshalIndent(xrayConfig, "", "  ")
		if err == nil {
			err = send(data, "config.json")
		}
	}
	if err != nil {
		logger.Error("Telegram Xray config backup:", err)
		t.SendMsgToTgbot(chatId, t.I18nBot("tgbot.answers.errorOperation"))
	}
}

// sendCallbackAnswerTgBot answers a callback query with a message.
func (t *Tgbot) sendCallbackAnswerTgBot(id string, message string) {
	params := telego.AnswerCallbackQueryParams{
		CallbackQueryID: id,
		Text:            message,
	}
	if err := bot.AnswerCallbackQuery(context.Background(), &params); err != nil {
		logger.Warning(err)
	}
}

// editMessageTgBot edits the text and reply markup of a message.
func (t *Tgbot) editMessageTgBot(chatId int64, messageID int, text string, inlineKeyboard ...*telego.InlineKeyboardMarkup) {
	params := telego.EditMessageTextParams{
		ChatID:    tu.ID(chatId),
		MessageID: messageID,
		Text:      text,
		ParseMode: "HTML",
	}
	if len(inlineKeyboard) > 0 {
		params.ReplyMarkup = t.withMainMenu(inlineKeyboard[0])
	} else if t.userStates != nil {
		params.ReplyMarkup = t.withMainMenu(nil)
	}
	if _, err := bot.EditMessageText(context.Background(), &params); err != nil {
		logger.Warning(err)
	}
}

// SendMsgToTgbotDeleteAfter sends a message and deletes it after a specified delay.
func (t *Tgbot) SendMsgToTgbotDeleteAfter(chatId int64, msg string, delayInSeconds int, replyMarkup ...telego.ReplyMarkup) {
	// Determine if replyMarkup was passed; otherwise, set it to nil
	var replyMarkupParam telego.ReplyMarkup
	if len(replyMarkup) > 0 {
		replyMarkupParam = replyMarkup[0] // Use the first element
	}

	// Send the message
	sentMsg, err := bot.SendMessage(context.Background(), &telego.SendMessageParams{
		ChatID:      tu.ID(chatId),
		Text:        msg,
		ReplyMarkup: replyMarkupParam, // Use the correct replyMarkup value
	})
	if err != nil {
		logger.Warning("Failed to send message:", err)
		return
	}

	// Delete the sent message after the specified number of seconds
	go func() {
		time.Sleep(time.Duration(delayInSeconds) * time.Second) // Wait for the specified delay
		t.deleteMessageTgBot(chatId, sentMsg.MessageID)         // Delete the message
	}()
}

// deleteMessageTgBot deletes a message from the chat.
func (t *Tgbot) deleteMessageTgBot(chatId int64, messageID int) {
	params := telego.DeleteMessageParams{
		ChatID:    tu.ID(chatId),
		MessageID: messageID,
	}
	if err := bot.DeleteMessage(context.Background(), &params); err != nil {
		logger.Warning("Failed to delete message:", err)
	} else {
		logger.Info("Message deleted successfully")
	}
}
