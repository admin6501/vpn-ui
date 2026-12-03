package service

import (
	"crypto/rand"
	"encoding/base32"
	"net"
	"net/netip"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type nativeActivitySink struct {
	accounts      atomic.Pointer[map[string]int64]
	events        chan<- clientActivityEvent
	samplesMu     sync.Mutex
	samples       map[string]map[string]nativeActivityWindow
	tunnelMu      sync.Mutex
	tunnels       map[string][]nativeTunnelSource
	recentTunnels map[string]*nativeClientActivity
}

var activeNativeActivity atomic.Pointer[nativeActivitySink]

func newNativeActivitySink(events chan<- clientActivityEvent) *nativeActivitySink {
	sink := &nativeActivitySink{events: events, samples: make(map[string]map[string]nativeActivityWindow),
		tunnels: make(map[string][]nativeTunnelSource), recentTunnels: make(map[string]*nativeClientActivity)}
	activeNativeActivity.Store(sink)
	return sink
}

type nativeActivitySample struct {
	key, email, protocol, ip string
	inbound                  int
	up, down                 int64
	counters                 bool
	trafficOnly              bool
	tunnelIP                 string
}

type nativeActivityWindow struct {
	track       *nativeClientActivity
	last        nativeActivitySample
	epoch       int64
	lastTraffic time.Time
}

// Sampled transports have no exact session boundaries. Attribute only bytes
// measured between two reliable samples of the same endpoint.
func observeNativeActivitySamples(scope string, samples []nativeActivitySample) {
	sink := activeNativeActivity.Load()
	if sink == nil {
		return
	}
	sink.samplesMu.Lock()
	defer sink.samplesMu.Unlock()
	old := sink.samples[scope]
	next := make(map[string]nativeActivityWindow)
	now := time.Now()
	for _, sample := range samples {
		email := accountKey(sample.email)
		epoch := sink.epoch(email)
		if epoch == 0 {
			continue
		}
		entry, ok := old[sample.key]
		newWindow := !ok || entry.epoch != epoch || accountKey(entry.last.email) != email ||
			entry.last.ip != sample.ip || entry.last.inbound != sample.inbound ||
			entry.last.counters != sample.counters ||
			(sample.counters && (sample.up < entry.last.up || sample.down < entry.last.down))
		if newWindow {
			entry.track.reportObservedEnd(0, 0)
			entry = nativeActivityWindow{epoch: epoch}
			if !sample.trafficOnly {
				entry.track = startNativeClientActivityWithVolume(sample.email, sample.protocol, sample.inbound, sample.ip, now, true, sample.counters)
			}
		} else if sample.trafficOnly {
			up, down := sample.up-entry.last.up, sample.down-entry.last.down
			if up != 0 || down != 0 {
				if entry.track == nil {
					entry.track = startNativeClientActivity(sample.email, sample.protocol, sample.inbound, sample.ip, now, true)
				}
				entry.track.report(up, down, false)
				entry.lastTraffic = now
			} else if entry.track != nil && now.Sub(entry.lastTraffic) >= time.Minute {
				entry.track.reportObservedEnd(0, 0)
				entry.track = nil
			}
		} else if sample.counters {
			entry.track.report(sample.up-entry.last.up, sample.down-entry.last.down, false)
		} else {
			entry.track.report(0, 0, false)
		}
		entry.last = sample
		next[sample.key] = entry
		delete(old, sample.key)
	}
	for _, entry := range old {
		entry.track.reportObservedEnd(0, 0)
	}
	if len(next) == 0 {
		delete(sink.samples, scope)
	} else {
		sink.samples[scope] = next
	}
	var tunnels []nativeTunnelSource
	for _, entry := range next {
		if entry.track != nil && entry.last.tunnelIP != "" {
			tunnels = append(tunnels, nativeTunnelSource{inbound: entry.last.inbound, address: entry.last.tunnelIP, track: entry.track})
		}
	}
	sink.setTunnels(scope, tunnels)
}

func clearNativeActivitySink(sink *nativeActivitySink) {
	activeNativeActivity.CompareAndSwap(sink, nil)
}

func (s *nativeActivitySink) epoch(email string) int64 {
	if s != nil {
		if accounts := s.accounts.Load(); accounts != nil {
			return (*accounts)[email]
		}
	}
	return 0
}

func (s *nativeActivitySink) send(event clientActivityEvent) {
	if s.epoch(event.Email) != event.Epoch {
		return
	}
	select {
	case s.events <- event:
	default:
	}
}

func activitySourceIP(value string) string {
	value = strings.TrimSpace(value)
	if host, _, err := net.SplitHostPort(value); err == nil {
		value = host
	}
	ip, err := netip.ParseAddr(value)
	if err != nil {
		return ""
	}
	ip = ip.Unmap()
	if (!ip.IsGlobalUnicast() && !ip.IsLoopback() && !ip.IsLinkLocalUnicast()) || ip.Zone() != "" {
		return ""
	}
	return ip.String()
}

// nativeClientActivity belongs to one daemon session or one observed connection
// window. The traffic counters here are independent of quota accounting.
type nativeClientActivity struct {
	mu            sync.Mutex
	sink          *nativeActivitySink
	event         clientActivityEvent
	invalidatedAt atomic.Int64
}

func startNativeClientActivity(email, protocol string, inbound int, ip string, start time.Time, observed bool) *nativeClientActivity {
	return startNativeClientActivityWithVolume(email, protocol, inbound, ip, start, observed, true)
}

func startNativeClientActivityWithVolume(email, protocol string, inbound int, ip string, start time.Time, observed, hasVolume bool) *nativeClientActivity {
	email = accountKey(email)
	sink := activeNativeActivity.Load()
	epoch := sink.epoch(email)
	if epoch == 0 {
		return nil
	}
	now := time.Now()
	if start.IsZero() || start.After(now) {
		start = now
	}
	enrolled := time.Unix(0, epoch)
	if start.Before(enrolled) {
		start = enrolled
		observed = true
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return nil
	}
	event := clientActivityEvent{
		Native: true, InboundID: inbound, Observed: observed,
		VolumeUnavailable: !hasVolume,
		Email:             email, Epoch: epoch, Protocol: protocol, IP: activitySourceIP(ip),
		ConnectionID: base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(id[:]),
		Start:        start.UnixMilli(), Seen: now.UnixMilli(),
	}
	sink.send(event)
	if event.IP != "" {
		ipEvent := event
		ipEvent.ConnectionID = ""
		sink.send(ipEvent)
	}
	return &nativeClientActivity{sink: sink, event: event}
}

func (s *nativeClientActivity) report(up, down int64, completed bool) {
	s.update(up, down, completed, false)
}

func (s *nativeClientActivity) reportAbsolute(up, down int64, completed bool) {
	s.update(up, down, completed, true)
}

func (s *nativeClientActivity) invalidateTunnel() {
	if s != nil {
		s.invalidatedAt.CompareAndSwap(0, time.Now().UnixMilli())
	}
}

func (s *nativeClientActivity) reportObservedEnd(up, down int64) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.event.Completed {
		return
	}
	s.invalidateTunnel()
	s.event.Upload += max(0, up)
	s.event.Download += max(0, down)
	s.event.Observed = true
	s.event.Completed = true
	s.sink.send(s.event)
}

func (s *nativeClientActivity) update(up, down int64, completed, absolute bool) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.event.Completed && !absolute {
		return
	}
	if absolute {
		s.event.Upload = max(s.event.Upload, up)
		s.event.Download = max(s.event.Download, down)
	} else {
		s.event.Upload += max(0, up)
		s.event.Download += max(0, down)
	}
	if !s.event.Completed {
		s.event.Seen = time.Now().UnixMilli()
		s.event.Completed = completed
		if completed {
			s.invalidateTunnel()
		}
	}
	s.sink.send(s.event)
}

func (s *nativeClientActivity) destination(host string) func() {
	if s == nil || s.event.IP == "" {
		return nil
	}
	domain := activityDomain(host)
	if domain == "" {
		return nil
	}
	started := time.Now()
	event := clientActivityEvent{
		Native: true, Email: s.event.Email, Epoch: s.event.Epoch,
		IP: s.event.IP, Domain: domain, Start: started.UnixMilli(),
	}
	s.sink.send(event)
	return func() {
		event.Completed = true
		event.Elapsed = time.Since(started).Milliseconds()
		s.sink.send(event)
	}
}
