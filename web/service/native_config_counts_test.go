package service

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/mhsanaei/3x-ui/v2/database/model"
)

func TestNativeConfigCountsInRenderers(t *testing.T) {
	for _, proto := range []model.Protocol{model.WGC, model.WireGuard, model.AWG, model.GRE} {
		for _, tc := range []struct{ count, deviceLimit, inboundLimit, want int }{
			{0, 0, 10, 1}, {2, 0, 10, 2}, {3, 5, 10, 3}, {5, 5, 10, 5}, {3, 0, 0, 3}, {9, 0, 0, 9},
		} {
			t.Run(fmt.Sprintf("%s/%v", proto, tc), func(t *testing.T) {
				field := "wireguardConfigs"
				if proto == model.AWG {
					field = "amneziawgConfigs"
				} else if proto == model.GRE {
					field = "greConfigs"
				}
				client := map[string]any{"email": "example", "enable": true, "slot": 0, "userLimitOverride": tc.deviceLimit}
				if tc.count > 0 {
					client[field] = tc.count
				}
				raw, err := json.Marshal(map[string]any{
					"userLimit": tc.inboundLimit, "clients": []any{client},
					"ipRanges": []string{"10.90.0.0/24"}, "clientNetwork": "10.91.0.0/24",
				})
				if err != nil {
					t.Fatal(err)
				}
				inbound := &model.Inbound{Id: 7, Protocol: proto, Listen: "192.0.2.1", Port: 51820, Settings: string(raw)}
				var got []string
				if proto == model.WGC {
					s := &WgcService{}
					if _, err := s.ReconcileKeys(inbound); err != nil {
						t.Fatal(err)
					}
					cfg, err := s.RenderClientConfigs(inbound, "example", "vpn.example")
					if err != nil {
						t.Fatal(err)
					}
					params, err := s.RenderClientParams(inbound, "example", "vpn.example")
					if err != nil || len(params) != tc.want {
						t.Fatalf("subscription: %d %v", len(params), err)
					}
					for _, c := range cfg {
						got = append(got, c.Config)
					}
				} else if proto == model.WireGuard {
					if _, err := ReconcileWireguardXrayKeys(inbound); err != nil {
						t.Fatal(err)
					}
					cfg, err := RenderWireguardXrayConfigs(inbound, "example", "vpn.example")
					if err != nil {
						t.Fatal(err)
					}
					for _, c := range cfg {
						got = append(got, c.Config)
					}
				} else if proto == model.AWG {
					s := &AwgService{}
					if _, err := s.ReconcileKeys(inbound); err != nil {
						t.Fatal(err)
					}
					cfg, err := s.RenderClientConfigs(inbound, "example", "vpn.example")
					if err != nil {
						t.Fatal(err)
					}
					params, err := s.RenderClientParams(inbound, "example", "vpn.example")
					if err != nil || len(params) != tc.want {
						t.Fatalf("subscription: %d %v", len(params), err)
					}
					for _, c := range cfg {
						got = append(got, c.Config)
					}
				} else {
					s := &GreService{}
					if _, err := s.ReconcilePeers(inbound); err != nil {
						t.Fatal(err)
					}
					cfg, err := s.RenderPeerConfigs(inbound, "example", "vpn.example")
					if err != nil {
						t.Fatal(err)
					}
					for _, c := range cfg {
						if c.ConfigLinux == "" || c.ConfigMikrotik == "" {
							t.Fatal("missing GRE platform variant")
						}
						got = append(got, c.ConfigMikrotik)
					}
				}
				if len(got) != tc.want {
					t.Fatalf("got %d profiles, want %d", len(got), tc.want)
				}
				unique := map[string]bool{}
				for _, c := range got {
					if c == "" || unique[c] {
						t.Fatal("empty or duplicated configuration")
					}
					unique[c] = true
				}
				var settings struct{ Clients []model.Client }
				if err := json.Unmarshal([]byte(inbound.Settings), &settings); err != nil {
					t.Fatal(err)
				}
				if settings.Clients[0].UserLimitOverride == nil || *settings.Clients[0].UserLimitOverride != tc.deviceLimit {
					t.Fatal("config generation changed the device limit")
				}
			})
		}
	}
}

func TestNativeConfigCountWriteRejectsExcessAndPreservesOtherFields(t *testing.T) {
	newAccountsDB(t)
	s := &AccountService{}
	entry := map[string]any{"email": "native@example.test", "enable": true, "userLimitOverride": float64(5), "wireguardConfigs": float64(3), "amneziawgConfigs": float64(2), "greConfigs": float64(5)}
	original, err := s.SaveAccountWithoutInbound(entry)
	if err != nil {
		t.Fatal(err)
	}
	if original.WireGuardConfigs != 3 || original.AmneziaWGConfigs != 2 || original.GREConfigs != 5 {
		t.Fatal("counts not stored")
	}
	next, err := s.SaveAccountWithoutInbound(map[string]any{"email": original.Email, "wireguardConfigs": float64(4)})
	if err != nil {
		t.Fatal(err)
	}
	if next.WireGuardConfigs != 4 || next.AmneziaWGConfigs != 2 || next.GREConfigs != 5 || next.UserLimitOverride == nil || *next.UserLimitOverride != 5 {
		t.Fatal("partial edit changed unrelated limits")
	}
	if _, err = s.SaveAccountWithoutInbound(map[string]any{"email": original.Email, "greConfigs": float64(6)}); err == nil || !strings.Contains(err.Error(), "device limit (5)") {
		t.Fatalf("expected device-limit error, got %v", err)
	}
	final, err := s.GetAccountByEmail(original.Email)
	if err != nil || final.GREConfigs != 5 {
		t.Fatalf("failed edit changed the account: %v", err)
	}
}

func TestNativeConfigLegacySlotsKeepIssuedKeysButExportDefault(t *testing.T) {
	inbound := &model.Inbound{
		Id: 7, Protocol: model.WGC, Listen: "192.0.2.1", Port: 51820,
		Settings: `{"userLimit":5,"ipRanges":["10.90.0.0/24"],"clients":[{"email":"legacy","enable":true,"wireguardConfigs":5}]}`,
	}
	service := &WgcService{}
	if _, err := service.ReconcileKeys(inbound); err != nil {
		t.Fatal(err)
	}
	before, err := service.RenderClientConfigs(inbound, "legacy", "vpn.example")
	if err != nil || len(before) != 5 {
		t.Fatalf("seed legacy peer slots: %d / %v", len(before), err)
	}
	var legacy map[string]any
	if err := json.Unmarshal([]byte(inbound.Settings), &legacy); err != nil {
		t.Fatal(err)
	}
	delete(legacy["clients"].([]any)[0].(map[string]any), "wireguardConfigs")
	raw, err := json.Marshal(legacy)
	if err != nil {
		t.Fatal(err)
	}
	inbound.Settings = string(raw)
	if _, err := service.ReconcileKeys(inbound); err != nil {
		t.Fatal(err)
	}
	settings, err := service.parseSettings(inbound)
	if err != nil || len(settings.Clients[0].Devices) != 5 {
		t.Fatal("automatic reconciliation discarded legacy keys")
	}
	after, err := service.RenderClientConfigs(inbound, "legacy", "vpn.example")
	if err != nil || len(after) != 1 || after[0].PublicKey != before[0].PublicKey || after[0].IP != before[0].IP {
		t.Fatal("legacy default did not retain the first profile and its address")
	}
}
