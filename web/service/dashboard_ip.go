package service

import (
	"net"
	"net/netip"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/mhsanaei/3x-ui/v2/config"
)

var publicIPv6Services = []string{
	"https://api6.ipify.org",
	"https://ipv6.icanhazip.com",
	"https://v6.api.ipinfo.io/ip",
	"https://ipv6.myexternalip.com/raw",
	"https://6.ident.me",
}

type dashboardIPCache struct {
	mu         sync.Mutex
	ip         string
	retryAfter time.Time
	refreshing bool
}

func (c *dashboardIPCache) address(now time.Time, lookup func() string) string {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.refreshing && !now.Before(c.retryAfter) {
		c.refreshing = true
		go func() {
			ip := lookup()
			delay := time.Minute
			if ip != "" {
				delay = 5 * time.Minute
			}
			c.mu.Lock()
			c.ip = ip
			c.retryAfter = time.Now().Add(delay)
			c.refreshing = false
			c.mu.Unlock()
		}()
	}
	return c.ip
}

func discoverDashboardIP(ipv6 bool) string {
	configured, _ := netip.ParseAddr(strings.TrimSpace(os.Getenv("VPNUI_PUBLIC_IP")))
	configured = configured.Unmap()
	if configured.IsValid() && configured.Is6() == ipv6 && configured.Zone() == "" {
		return configured.String()
	}
	interfaces, _ := net.InterfaceAddrs()
	if ip := publicDashboardInterfaceIP(interfaces, ipv6); ip != "" {
		return ip
	}
	if config.IsOffline() {
		return ""
	}
	endpoints := publicIPv4Services
	if ipv6 {
		endpoints = publicIPv6Services
	}
	return probeDashboardIP(endpoints, ipv6)
}

// A server behind NAT may need an external probe, but publicly assigned
// interface addresses also work when all of the probe endpoints are blocked.
func publicDashboardInterfaceIP(interfaces []net.Addr, ipv6 bool) string {
	for _, address := range interfaces {
		prefix, err := netip.ParsePrefix(address.String())
		if err != nil {
			continue
		}
		ip := prefix.Addr().Unmap()
		if ip.Is6() == ipv6 && validPublicActivityIP(ip) {
			return ip.String()
		}
	}
	return ""
}

func probeDashboardIP(endpoints []string, ipv6 bool) string {
	for _, url := range endpoints {
		ip, err := netip.ParseAddr(getPublicIP(url))
		ip = ip.Unmap()
		if err == nil && ip.Is6() == ipv6 && validPublicActivityIP(ip) {
			return ip.String()
		}
	}
	return ""
}
