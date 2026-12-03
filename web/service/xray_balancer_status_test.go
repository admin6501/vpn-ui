package service

import (
	"testing"
	"time"

	"github.com/mhsanaei/3x-ui/v2/xray"
)

func TestBalancerRecentlyUsedUsesEachFreshSelection(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	status := func(tag string, age time.Duration) BalancerStatus {
		return BalancerStatus{Tag: tag, Last: &xray.BalancerSelection{Outbound: "upstream", At: now.Add(-age).UnixMilli()}}
	}
	blocked := status("blocked", time.Second)
	blocked.LastBlocked = true
	preferredOnly := BalancerStatus{Tag: "preferred", Preferred: "upstream", Available: true}
	rows := []BalancerStatus{
		blocked, preferredOnly, status("future", -time.Second), status("old", 30*time.Second),
		status("failover", 9*time.Second), status("gateway", 3*time.Second),
	}
	for _, row := range rows {
		want := row.Tag == "failover" || row.Tag == "gateway"
		if got := row.usedRecently(now); got != want {
			t.Errorf("%s recently used = %t, want %t", row.Tag, got, want)
		}
	}
	later := now.Add(22 * time.Second)
	if rows[4].usedRecently(later) || !rows[5].usedRecently(later) {
		t.Error("the older dispatch should expire independently of the recent dispatch")
	}
}

func TestHighlightLatestBalancerDispatch(t *testing.T) {
	now := time.Now()
	rows := []BalancerStatus{
		{Tag: "gateway", Preferred: "master", Last: &xray.BalancerSelection{Outbound: "master", At: now.Add(-time.Second).UnixMilli()}},
		{Tag: "rotation", Last: &xray.BalancerSelection{Outbound: "other", At: now.UnixMilli()}},
	}
	markLatestBalancer(rows, now)
	if rows[0].RecentlyUsed || !rows[1].RecentlyUsed {
		t.Fatalf("only the latest dispatch should be highlighted: %+v", rows)
	}
}
