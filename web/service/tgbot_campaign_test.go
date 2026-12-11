package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"github.com/mymmrac/telego"
)

func TestTelegramCampaignHonorsExplicitOwnershipAndDeliversOwnerBrand(t *testing.T) {
	newAccountsDB(t)
	db := database.GetDB()
	var root model.User
	if err := db.Where("is_panel_owner").Take(&root).Error; err != nil {
		t.Fatal(err)
	}
	first := model.User{Username: "campaign-first", Enable: true, Permissions: model.PermEditClient}
	second := model.User{Username: "campaign-second", Enable: true, Permissions: model.PermEditClient}
	service := &Tgbot{}
	for i, user := range []*model.User{&root, &first, &second} {
		if i > 0 {
			if err := db.Create(user).Error; err != nil {
				t.Fatal(err)
			}
			if err := SaveTelegramManagerFeatures(db, &root, user.Id, TelegramFeatureBrand|TelegramFeatureSupport|TelegramFeatureSingle|TelegramFeatureGroup); err != nil {
				t.Fatal(err)
			}
			if err := service.SaveTelegramManagerBrand(user, TelegramManagerBrand{Name: user.Username, Support: "@" + strings.ReplaceAll(user.Username, "-", "_") + "_help"}); err != nil {
				t.Fatal(err)
			}
		}
		chat := int64(800 + i)
		if err := db.Model(&model.TelegramManager{}).Where("user_id=?", user.Id).Assign(model.TelegramManager{TelegramID: &chat}).
			FirstOrCreate(&model.TelegramManager{UserID: user.Id}).Error; err != nil {
			t.Fatal(err)
		}
		account := model.Account{Email: user.Username + "@campaign.test", OwnerAdminID: user.Id, OwnerConfirmed: true, TgID: int64(900 + i), TelegramConnectedAt: time.Now().UnixMilli()}
		if err := db.Create(&account).Error; err != nil {
			t.Fatal(err)
		}
		if err := db.Table("accounts").Where("id=?", account.Id).UpdateColumn("telegram_connected_at", time.Now().UnixMilli()).Error; err != nil {
			t.Fatal(err)
		}

	}
	var foreign model.Account
	if err := db.Where("owner_admin_id=?", second.Id).Take(&foreign).Error; err != nil {
		t.Fatal(err)
	}
	picked, err := campaignSelection(db, &root, "id:"+strconv.Itoa(foreign.Id))
	if err != nil || len(picked) != 1 || picked[0].ID != foreign.Id {
		t.Fatalf("button selector did not resolve the intended account: %v, %v", picked, err)
	}
	picked, err = campaignSelection(db, &first, "id:"+strconv.Itoa(foreign.Id))
	if err != nil || len(picked) != 0 {
		t.Fatalf("button selector escaped sender ownership: %v, %v", picked, err)
	}
	if _, err := campaignSelection(db, &root, ""); err == nil {
		t.Fatal("empty owner selection was accepted")
	}
	scoped, err := campaignSelection(db, &first, "own,client:"+second.Username+"@campaign.test")
	if err != nil || len(scoped) != 1 || scoped[0].OwnerID != first.Id {
		t.Fatalf("cross-owner access: %v, %v", scoped, err)
	}
	received := make(chan string, 4)
	var firstRateLimit atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			ChatID int64  `json:"chat_id"`
			Text   string `json:"text"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		if request.ChatID == 901 && !firstRateLimit.Swap(true) {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"ok":false,"error_code":429,"description":"Too Many Requests","parameters":{"retry_after":3}}`))
			return
		}
		received <- strconv.FormatInt(request.ChatID, 10) + ":" + request.Text
		_, _ = w.Write([]byte(`{"ok":true,"result":{"message_id":1,"date":1,"chat":{"id":901,"type":"private"}}}`))
	}))
	defer server.Close()
	client, err := telego.NewBot("123456789:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", telego.WithAPIServer(server.URL), telego.WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatal(err)
	}
	tgBotMutex.Lock()
	oldBot, oldRunning := bot, isRunning
	bot, isRunning = client, true
	tgBotMutex.Unlock()
	defer func() { tgBotMutex.Lock(); bot, isRunning = oldBot, oldRunning; tgBotMutex.Unlock() }()
	service.campaignCommand(800, "campaign", &telego.Message{Text: "/campaign owner:" + strconv.Itoa(first.Id) + ",owner:" + strconv.Itoa(second.Id) + "\nExample message"})
	if len(received) != 2 {
		t.Fatalf("want two preview messages, got %d", len(received))
	}
	<-received
	<-received
	var draft model.TelegramCampaign
	if err := db.Where("actor_id=? AND state=?", root.Id, "draft").Take(&draft).Error; err != nil {
		t.Fatal(err)
	}
	service.SendTelegramCampaigns()
	if len(received) != 0 {
		t.Fatal("unconfirmed campaign was sent")
	}
	if err := service.confirmTelegramCampaign(db, &root, 800, draft.ID); err != nil {
		t.Fatal(err)
	}
	if err := service.confirmTelegramCampaign(db, &root, 800, draft.ID); err == nil {
		t.Fatal("duplicate confirmation succeeded")
	}
	service.SendTelegramCampaigns()
	if len(received) != 0 {
		t.Fatal("rate limited message was counted as accepted")
	}
	var retry model.TelegramCampaignTarget
	if err := db.Where("campaign_id=? AND reason=?", draft.ID, "rate_limited").Take(&retry).Error; err != nil || retry.State != "queued" || retry.NextAt <= time.Now().UnixMilli() {
		t.Fatalf("Telegram Retry-After was not persisted: %+v, %v", retry, err)
	}
	service.SendTelegramCampaigns()
	if len(received) != 0 {
		t.Fatal("campaign queue ignored the Telegram cooldown")
	}
	if err := db.Model(&retry).UpdateColumn("next_at", 0).Error; err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"901:@campaign_first_help", "902:@campaign_second_help"} {
		service.SendTelegramCampaigns()
		select {
		case delivered := <-received:
			chat, support, _ := strings.Cut(want, ":")
			if !strings.HasPrefix(delivered, chat+":") || !strings.Contains(delivered, support) || !strings.Contains(delivered, "Example message") {
				t.Fatalf("incorrect campaign delivery: %q, want %q", delivered, want)
			}
		default:
			t.Fatalf("queued delivery was not sent: %s", campaignStatus(db, root.Id, draft.ID))
		}
	}
	service.SendTelegramCampaigns()
	if len(received) != 0 {
		t.Fatal("campaign retried confirmed send")
	}
	if report := service.campaignRecipientStatus(db, &root, draft.ID, 1); !strings.Contains(report, "sent") ||
		!strings.Contains(report, "campaign-first@campaign.test") || strings.Contains(report, "پایان —") {
		t.Fatalf("recipient report did not include the delivery and its completion time: %s", report)
	}
	if report := service.campaignRecipientStatus(db, &first, draft.ID, 1); strings.Contains(report, "campaign-first@campaign.test") {
		t.Fatal("administrator read a report owned by another sender")
	}

	if report := campaignStatus(db, root.Id, draft.ID); !strings.Contains(report, "sent : 2") {
		t.Fatal(report)
	}
	service.campaignCommand(800, "campaign", &telego.Message{
		Text: "/campaign owner:" + strconv.Itoa(first.Id) + "\nBlocked without support",
	})
	if len(received) != 2 {
		t.Fatalf("want two preview messages, got %d", len(received))
	}
	<-received
	<-received
	var blocked model.TelegramCampaign
	if err := db.Where("actor_id=? AND state=?", root.Id, "draft").Take(&blocked).Error; err != nil {
		t.Fatal(err)
	}
	if err := service.confirmTelegramCampaign(db, &root, 800, blocked.ID); err != nil {
		t.Fatal(err)
	}
	if err := service.SaveTelegramManagerBrand(&first, TelegramManagerBrand{Name: "First"}); err != nil {
		t.Fatal(err)
	}
	service.SendTelegramCampaigns()
	if len(received) != 0 {
		t.Fatal("a client received a message without their owner's support ID")
	}
	if report := campaignStatus(db, root.Id, blocked.ID); !strings.Contains(report, "owner_brand_or_support_missing") {
		t.Fatal(report)
	}
}

func TestTelegramCampaignPartsRetainUTF16Formatting(t *testing.T) {
	header := "/campaign own\n"
	text := strings.Repeat("😀", 1499) + "چار" + "\nپاراگراف"
	offset := campaignTextUnits(header)
	entities := []telego.MessageEntity{
		{Type: "bold", Offset: offset + 2998, Length: 3},
		{Type: "italic", Offset: offset + 3002, Length: campaignTextUnits("پاراگراف")},
	}
	parts := campaignParts(header+text, len(header), entities)
	if len(parts) != 2 || parts[0].Text+parts[1].Text != text || campaignTextUnits(parts[0].Text) != 3000 {
		t.Fatalf("incorrect split: %d parts", len(parts))
	}
	if len(parts[0].Entities) != 1 || parts[0].Entities[0].Length != 2 ||
		len(parts[1].Entities) != 2 || parts[1].Entities[0].Offset != 0 ||
		parts[1].Entities[0].Length != 1 || parts[1].Entities[1].Offset != 2 {
		t.Fatalf("incorrect formatting after split: %#v %#v", parts[0].Entities, parts[1].Entities)
	}
}
