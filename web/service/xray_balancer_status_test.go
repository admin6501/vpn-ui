package service

import (
	"testing"
	"time"

	"github.com/mhsanaei/3x-ui/v2/xray"
)

func TestMostRecentBalancerUsesActualFreshSelections(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	status := func(tag string, age time.Duration) BalancerStatus {
		return BalancerStatus{Tag: tag, Last: &xray.BalancerSelection{Outbound: "upstream", At: now.Add(-age).UnixMilli()}}
	}
	blocked := status("blocked", time.Second)
	blocked.LastBlocked = true
	preferredOnly := BalancerStatus{Tag: "preferred", Preferred: "upstream", Available: true}
	rows := []BalancerStatus{
		blocked, preferredOnly, status("future", -time.Second), status("old", 30*time.Second),
		status("round-robin", 9*time.Second), status("gateway", 3*time.Second),
	}
	if got := mostRecentBalancer(rows, now); got != "gateway" {
		t.Fatalf("most recent balancer = %q", got)
	}
	if got := mostRecentBalancer(rows[:4], now); got != "" {
		t.Fatalf("a stale, future, blocked or preferred-only route was highlighted: %q", got)
	}
}
