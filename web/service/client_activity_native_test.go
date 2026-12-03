package service

import (
	"context"
	"testing"
	"time"

	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
)

func TestClientActivityNativeTunnelAndPeerCounters(t *testing.T) {
	newAccountsDB(t)
	db := database.GetDB()
	owner := &model.User{Enable: true, IsPanelOwner: true}
	inbound := &model.Inbound{Tag: "local-openvpn", Remark: "Production VPN", Protocol: model.OPENVPN}
	if err := db.Create(inbound).Error; err != nil {
		t.Fatal(err)
	}
	account := &model.Account{Email: "registered-client"}
	if err := db.Create(account).Error; err != nil {
		t.Fatal(err)
	}
	if err := SetClientActivity(owner, account.Email, true); err != nil {
		t.Fatal(err)
	}
	if err := db.First(account, account.Id).Error; err != nil {
		t.Fatal(err)
	}
	events := make(chan clientActivityEvent, 32)
	sink := newNativeActivitySink(events)
	t.Cleanup(func() { clearNativeActivitySink(sink) })
	epochs := map[string]int64{account.Email: account.ActivitySince}
	sink.accounts.Store(&epochs)
	if record := startNativeClientActivity("unmonitored", "ssh", 0, "192.0.2.1", time.Now(), false); record != nil {
		t.Fatal("an account outside opt-in was recorded")
	}
	radius := &RadiusService{sessions: map[string]*radiusSession{
		"one": {email: account.Email, protocol: "openvpn", inboundId: inbound.Id, ip: "10.2.2.10", sourceIP: "203.0.113.15", started: time.Now()},
	}}
	collect := radius.ClientActivityObserver()
	collect("openvpn", "10.2.2.10", "another-client", 100, 100)
	collect("openvpn", "10.2.2.10", account.Email, 11, 12)
	bindings, err := sink.tunnelBindings()
	if err != nil || len(bindings) != 1 {
		t.Fatalf("unexpected tunnel bindings: %v %v", bindings, err)
	}
	binding := bindings["local-openvpn\x0010.2.2.10"]
	recording := []clientActivityEvent{
		{Email: account.Email, Epoch: account.ActivitySince, IP: "10.2.2.10", TunnelID: binding.ID, Domain: "example.test", Start: time.Now().UnixMilli()},
	}
	replacement := &radiusSession{email: account.Email, protocol: "openvpn", inboundId: inbound.Id, ip: "10.2.2.10", started: time.Now()}
	radius.sessions["one"] = replacement
	collect("openvpn", "10.2.2.10", account.Email, 300, 400)
	for len(events) > 0 {
		recording = append(recording, <-events)
	}
	if err := persistClientActivity(recording, time.Now()); err != nil {
		t.Fatal(err)
	}
	first, err := ClientActivityDetailsFor(context.Background(), owner, account.Id, 1, 1, 1, "en-US")
	if err != nil || len(first.Sessions) != 1 || first.Sessions[0].Tag != "local-openvpn" || first.Sessions[0].InboundName != "Production VPN" ||
		first.Sessions[0].Upload != 11 || first.Sessions[0].Download != 12 || len(first.IPs) != 1 ||
		first.IPs[0].IP != "203.0.113.15" || len(first.Domains) != 1 {
		t.Fatalf("incorrect native activity: %+v %v", first, err)
	}
	old := recording[0]
	old.Domain = "old-connection.test"
	radius.ClientActivityObserver() // publishes the replacement's scope
	old.Start = time.Now().UnixMilli() + 1
	if err := persistClientActivity([]clientActivityEvent{old}, time.Now()); err != nil {
		t.Fatal(err)
	}
	second, err := ClientActivityDetailsFor(context.Background(), owner, account.Id, 1, 1, 1, "en-US")
	if err != nil || len(second.Domains) != 1 {
		t.Fatalf("stale tunnel token was used after address reuse: %+v %v", second, err)
	}

	sample := nativeActivitySample{key: "peer", email: account.Email, protocol: "wg-c", ip: "192.0.2.1", counters: true, up: 1000, down: 500}
	observeNativeActivitySamples("wg-c", []nativeActivitySample{sample})
	sample.up, sample.down = 1050, 575
	observeNativeActivitySamples("wg-c", []nativeActivitySample{sample})
	observeNativeActivitySamples("wg-c", nil)
	recording = nil
	for len(events) > 0 {
		recording = append(recording, <-events)
	}
	if err := persistClientActivity(recording, time.Now()); err != nil {
		t.Fatal(err)
	}
	var peer model.ClientActivitySession
	if err := db.Where("protocol = ?", "wg-c").First(&peer).Error; err != nil || !peer.Observed ||
		peer.Upload != 50 || peer.Download != 75 || peer.EndedAt == 0 {
		t.Fatalf("previous kernel traffic was counted or sampled interval is invalid: %+v %v", peer, err)
	}
}
