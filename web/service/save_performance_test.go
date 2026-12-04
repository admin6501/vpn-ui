package service

import (
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"github.com/mhsanaei/3x-ui/v2/xray"
	"github.com/xtls/xray-core/app/proxyman/command"
	"google.golang.org/grpc"
)

type delayedSaveAPI struct {
	command.UnimplementedHandlerServiceServer
	entered chan struct{}
}

func (s delayedSaveAPI) AlterInbound(ctx context.Context, _ *command.AlterInboundRequest) (*command.AlterInboundResponse, error) {
	select {
	case s.entered <- struct{}{}:
	default:
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(300 * time.Millisecond):
		return &command.AlterInboundResponse{}, nil
	}
}

func TestClientSaveWithSlowXray(t *testing.T) {
	newAccountsDB(t)
	db := database.GetDB()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	t.Cleanup(server.Stop)
	entered := make(chan struct{}, 2)
	command.RegisterHandlerServiceServer(server, delayedSaveAPI{entered: entered})
	go server.Serve(listener)
	dir := t.TempDir()
	t.Setenv("VPNUI_BIN_FOLDER", dir)
	if err := os.WriteFile(xray.GetBinaryPath(), []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}
	p = xray.NewTestProcess(&xray.Config{InboundConfigs: []xray.InboundConfig{{Tag: "api", Port: listener.Addr().(*net.TCPAddr).Port}}}, filepath.Join(dir, "config.json"))
	if err := p.Start(); err != nil {
		t.Fatal(err)
	}
	<-p.Done()
	const oldID = "238b9a2c-f556-4b79-bc1a-0de178ad6867"
	inbound := model.Inbound{Protocol: model.VLESS, Tag: "bench", Enable: true, Settings: `{"clients":[{"email":"client","enable":true,"totalGB":100,"id":"` + oldID + `"}]}`}
	if err := db.Create(&inbound).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&xray.ClientTraffic{InboundId: inbound.Id, Email: "client", Enable: true, Total: 100}).Error; err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	started := time.Now()
	go func() {
		_, err := (&InboundService{}).UpdateInboundClient(&model.Inbound{Id: inbound.Id, Settings: `{"clients":[{"email":"client","enable":true,"totalGB":100,"id":"aa556881-e175-46ba-aa14-d52b6b22b079"}]}`}, oldID)
		done <- err
	}()
	select {
	case <-entered:
	case err := <-done:
		t.Fatalf("save completed before the API call: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("no API call")
	}
	var committed model.Inbound
	if err := db.First(&committed, inbound.Id).Error; err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(committed.Settings, "aa556881-e175-46ba-aa14-d52b6b22b079") {
		t.Error("Xray called before the settings were committed")
	}
	writeStarted := time.Now()
	if err := db.Create(&model.Setting{Key: "concurrent-save", Value: "1"}).Error; err != nil {
		t.Fatal(err)
	}
	writeDuration := time.Since(writeStarted)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	t.Logf("save=%v concurrent SQLite write=%v", time.Since(started), writeDuration)
	select {
	case <-entered: // The credential edit also added the new user.
	default:
		t.Fatal("missing second Xray call for the credential update")
	}
	started = time.Now()
	restart, err := (&InboundService{}).UpdateInboundClient(&model.Inbound{Id: inbound.Id,
		Settings: `{"clients":[{"email":"client","enable":true,"totalGB":100,"id":"aa556881-e175-46ba-aa14-d52b6b22b079","comment":"updated"}]}`},
		"aa556881-e175-46ba-aa14-d52b6b22b079")
	t.Logf("comment-only save=%v", time.Since(started))
	if err != nil || restart || len(entered) != 0 {
		t.Fatalf("comment-only edit touched the live core: restart=%t, err=%v, calls=%d", restart, err, len(entered))
	}
	if err := db.First(&committed, inbound.Id).Error; err != nil || !strings.Contains(committed.Settings, `"comment": "updated"`) {
		t.Fatalf("comment was not committed: %v", err)
	}

	started = time.Now()
	restart, err = (&InboundService{}).UpdateInboundClient(&model.Inbound{Id: inbound.Id,
		Settings: `{"clients":[{"email":"client","enable":true,"totalGB":200,"id":"aa556881-e175-46ba-aa14-d52b6b22b079","comment":"updated"}]}`},
		"aa556881-e175-46ba-aa14-d52b6b22b079")
	t.Logf("quota extension=%v", time.Since(started))
	if err != nil || restart || len(entered) != 0 {
		t.Fatalf("active quota extension touched the live core: restart=%t, err=%v, calls=%d", restart, err, len(entered))
	}
	var traffic xray.ClientTraffic
	if err := db.Where("email = ?", "client").First(&traffic).Error; err != nil || traffic.Total != 200 {
		t.Fatalf("extended quota was not committed: quota=%d, err=%v", traffic.Total, err)
	}

	const addedID = "7b92bdc1-1000-44bf-bbea-23f50f034efb"
	go func() {
		_, err := (&InboundService{}).AddInboundClient(&model.Inbound{Id: inbound.Id,
			Settings: `{"clients":[{"email":"second-client","enable":true,"id":"` + addedID + `"}]}`})
		done <- err
	}()
	select {
	case <-entered:
	case err := <-done:
		t.Fatalf("add completed before the API call: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("no API call for the new client")
	}
	if err := db.First(&committed, inbound.Id).Error; err != nil || !strings.Contains(committed.Settings, addedID) {
		t.Errorf("new client was not committed before Xray was called: %v", err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}

}

func TestAdminSaveWithManyGroups(t *testing.T) {
	newAccountsDB(t)
	db := database.GetDB()
	admin := model.User{Username: "save-admin", Enable: true}
	if err := db.Create(&admin).Error; err != nil {
		t.Fatal(err)
	}
	var marker model.Setting
	if err := db.Where("key = ?", adminGroupsMigrationKey).Assign(map[string]any{"value": "1"}).
		FirstOrCreate(&marker, model.Setting{Key: adminGroupsMigrationKey}).Error; err != nil {
		t.Fatal(err)
	}
	groups := make([]model.ClientGroup, 150)
	for i := range groups {
		groups[i].Name = fmt.Sprintf("Group %d", i)
	}
	if err := db.Create(&groups).Error; err != nil {
		t.Fatal(err)
	}
	ids := make([]int, 0, len(groups))
	for _, group := range groups {
		ids = append(ids, group.ID)
	}
	spec := AdminSpec{Username: admin.Username, Enable: true, GroupIDs: &ids}
	service := &AdminService{}
	if err := service.UpdateAdmin(admin.Id, spec); err != nil {
		t.Fatal(err)
	}
	started := time.Now()
	for range 20 {
		if err := service.UpdateAdmin(admin.Id, spec); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("average full admin save with unchanged group permissions=%v", time.Since(started)/20)
	ids = ids[:1]
	if err := service.UpdateAdmin(admin.Id, spec); err != nil {
		t.Fatal(err)
	}
	granted, err := adminGroupIDs(db, admin.Id)
	if err != nil || len(granted) != 1 || granted[0] != ids[0] {
		t.Fatalf("group permissions = %v, %v", granted, err)
	}
}
