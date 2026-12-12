package sub

import (
	"testing"

	"github.com/mhsanaei/3x-ui/v2/database/model"
	"github.com/mhsanaei/3x-ui/v2/xray"
)

func TestFairUseSubscriptionVisibility(t *testing.T) {
	const visible = "visible@example.com"
	const hidden = "hidden@example.com"
	scope := subScope{
		accounts: map[string]*model.Account{
			visible: {Email: visible, FairUse: &model.FairUsePolicy{ShowOnSub: true, ThresholdBytes: 120, DownKBps: 320, UpKBps: 160}},
			hidden:  {Email: hidden, FairUse: &model.FairUsePolicy{ThresholdBytes: 120, DownKBps: 640, UpKBps: 320}},
		},
		traffics: map[string]identityTraffic{
			visible: {ok: true, traffic: xray.ClientTraffic{Up: 20, Down: 100}},
			hidden:  {ok: true, traffic: xray.ClientTraffic{Up: 120}},
		},
	}
	policies := scope.fairUsePolicies()
	if len(policies) != 1 || policies[0].Email != visible || !policies[0].Active {
		t.Fatalf("unexpected subscription data: %+v", policies)
	}
}
