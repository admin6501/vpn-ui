package service

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDashboardPublicInterfaceIPv4WithoutIPv6(t *testing.T) {
	var addresses []net.Addr
	for _, v := range []string{"127.0.0.1/8", "192.168.10.1/24", "100.64.5.1/24", "8.8.4.4/24", "fe80::1/64"} {
		ip, prefix, err := net.ParseCIDR(v)
		if err != nil {
			t.Fatal(err)
		}
		prefix.IP = ip
		addresses = append(addresses, prefix)
	}
	if got := publicDashboardInterfaceIP(addresses, false); got != "8.8.4.4" {
		t.Errorf("IPv4 = %q", got)
	}
	if got := publicDashboardInterfaceIP(addresses, true); got != "" {
		t.Errorf("IPv6 = %q, want unavailable", got)
	}
}

func TestDashboardPublicIPProbeChecksFamily(t *testing.T) {
	t.Setenv("VPNUI_OFFLINE", "")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, map[string]string{
			"/not-an-address": "Access denied",
			"/wrong-family":   "2606:4700::1111",
			"/ipv4":           "8.8.4.4",
		}[r.URL.Path])
	}))
	defer server.Close()
	endpoints := []string{server.URL + "/not-an-address", server.URL + "/wrong-family", server.URL + "/ipv4"}
	if got := probeDashboardIP(endpoints, false); got != "8.8.4.4" {
		t.Errorf("IPv4 = %q", got)
	}
}

func TestDashboardPublicIPRefreshIsIndependentAndRetriesFailure(t *testing.T) {
	var ipv4, ipv6 dashboardIPCache
	now := time.Now()
	blockIPv6 := make(chan struct{})
	t.Cleanup(func() { close(blockIPv6) })
	ipv6.address(now, func() string {
		<-blockIPv6
		return ""
	})
	await := func(cache *dashboardIPCache, want string) {
		t.Helper()
		deadline := time.Now().Add(time.Second)
		for time.Now().Before(deadline) {
			cache.mu.Lock()
			done, address := !cache.refreshing, cache.ip
			cache.mu.Unlock()
			if done {
				if address != want {
					t.Fatalf("cached address = %q, want %q", address, want)
				}
				return
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatal("address refresh did not finish")
	}
	ipv4.address(now, func() string { return "" })
	await(&ipv4, "")
	ipv4.address(now.Add(2*time.Minute), func() string { return "8.8.4.4" })
	await(&ipv4, "8.8.4.4")
}
