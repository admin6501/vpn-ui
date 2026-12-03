package service

import (
	"strconv"
	"strings"

	"github.com/mhsanaei/3x-ui/v2/web/service/rbridge"
)

// Called under the session lock. A lease is associated with an authenticated
// station, unlike the address of the daemon sending the accounting request.
func (s *RadiusService) claimedActivitySource(protocol string, inbound int, ip string) string {
	prefix := protocol + ":" + strconv.Itoa(inbound) + ":"
	for station, claimed := range s.stationIP {
		if claimed != ip || !strings.HasPrefix(station, prefix) {
			continue
		}
		address := strings.SplitN(strings.TrimPrefix(station, prefix), ":", 2)
		if len(address) == 2 {
			if end := strings.LastIndexByte(address[1], ':'); end >= 0 {
				return activitySourceIP(address[1][:end])
			}
		}
	}
	return ""
}

func (s *radiusSession) startActivity() {
	if s.activity != nil {
		sink := activeNativeActivity.Load()
		if s.activity.invalidatedAt.Load() != 0 ||
			(s.activity.sink == sink && s.activity.event.Epoch == sink.epoch(accountKey(s.email))) {
			return
		}
		s.activity.reportObservedEnd(0, 0)
	}
	switch s.protocol {
	case "l2tp", "openvpn", "openconnect", "sstp", "pptp", "ikev2":
		s.activity = startNativeClientActivity(s.email, s.protocol, s.inboundId, s.sourceIP, s.started, s.observed)
	}
}

// ClientActivityObserver ties NFT deltas to the session that held the address
// before collection. If the address was reassigned during the read, leave the
// delta out of connection history instead of charging a different session.
func (s *RadiusService) ClientActivityObserver() func(string, string, string, int64, int64) {
	sink := activeNativeActivity.Load()
	if sink == nil {
		return nil
	}
	type key struct{ protocol, ip string }
	type instance struct {
		id    string
		row   *radiusSession
		track *nativeClientActivity
		email string
	}
	s.mu.Lock()
	snapshot := make(map[key]instance)
	var tunnels []nativeTunnelSource
	for id, row := range s.sessions {
		if sink.epoch(accountKey(row.email)) == 0 {
			continue
		}
		if row.protocol == "openconnect" && row.heard.IsZero() && strings.HasPrefix(id, "oc:") && !s.ocIsActive(row.ip) {
			continue
		}
		row.startActivity()
		if row.activity != nil && row.activity.invalidatedAt.Load() == 0 {
			row.activity.report(0, 0, false)
			snapshot[key{row.protocol, row.ip}] = instance{id, row, row.activity, row.email}
			tunnels = append(tunnels, nativeTunnelSource{inbound: row.inboundId, address: row.ip, track: row.activity})
		}
	}
	s.mu.Unlock()
	sink.setTunnels("radius", tunnels)
	if len(snapshot) == 0 {
		return nil
	}
	return func(protocol, ip, email string, up, down int64) {
		entry := snapshot[key{protocol, ip}]
		if entry.track == nil || !sameEmail(entry.email, email) {
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.sessions[entry.id] == entry.row && entry.row.activity == entry.track && entry.track.invalidatedAt.Load() == 0 {
			entry.track.report(up, down, false)
		}
	}
}

// ObserveLocalActivity uses the kernel peer counters for WireGuard-family and
// GRE peers where netlink reports an independent interface counter.
func (s *RadiusService) ObserveLocalActivity(protocol string, live []rbridge.Live) {
	if protocol != "wg-c" && protocol != "awg" && protocol != "gre" {
		return
	}
	samples := make([]nativeActivitySample, 0, len(live))
	for _, peer := range live {
		if protocol == "gre" && !peer.PerPeerCounters && !strings.Contains(peer.DeviceKey, "|") {
			continue // a configured static interface does not prove a connection
		}
		samples = append(samples, nativeActivitySample{
			key: peer.DeviceKey, email: peer.Email, protocol: protocol, inbound: peer.InboundID,
			ip: peer.SourceIP, up: peer.Received, down: peer.Sent, counters: peer.PerPeerCounters,
			trafficOnly: protocol == "gre" && peer.PerPeerCounters, tunnelIP: peer.TunnelIP,
		})
	}
	observeNativeActivitySamples(protocol, samples)
}
