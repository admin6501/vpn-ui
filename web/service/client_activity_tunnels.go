package service

import (
	"net/netip"
	"time"

	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
)

type nativeTunnelSource struct {
	inbound int
	address string
	track   *nativeClientActivity
}

// Keys pair the inbound tag with a verified tunnel address. The activity ID
// expires with that tunnel so a reused address cannot inherit its attribution.
type nativeTunnelBinding struct {
	Email string
	Epoch int64
	IP    string
	ID    string
}

func (s *nativeActivitySink) setTunnels(scope string, list []nativeTunnelSource) {
	s.tunnelMu.Lock()
	defer s.tunnelMu.Unlock()
	ids := make(map[string]bool, len(list))
	for _, source := range list {
		id := source.track.event.ConnectionID
		ids[id] = true
		s.recentTunnels[id] = source.track
	}
	for _, previous := range s.tunnels[scope] {
		if !ids[previous.track.event.ConnectionID] {
			previous.track.invalidateTunnel()
		}
	}
	cutoff := time.Now().Add(-15 * time.Second).UnixMilli()
	for id, track := range s.recentTunnels {
		if end := track.invalidatedAt.Load(); end != 0 && end < cutoff {
			delete(s.recentTunnels, id)
		}
	}
	if len(list) == 0 {
		delete(s.tunnels, scope)
	} else {
		s.tunnels[scope] = list
	}
}

// Tunnel events arrive in batches. Retain the binding briefly after detach so a
// destination already observed before disconnect can still be saved.
func (s *nativeActivitySink) tunnelHistory(now time.Time) map[string]*nativeClientActivity {
	s.tunnelMu.Lock()
	defer s.tunnelMu.Unlock()
	cutoff := now.Add(-15 * time.Second).UnixMilli()
	tracks := make(map[string]*nativeClientActivity, len(s.recentTunnels))
	for id, track := range s.recentTunnels {
		if end := track.invalidatedAt.Load(); end != 0 && end < cutoff {
			delete(s.recentTunnels, id)
			continue
		}
		tracks[id] = track
	}
	return tracks
}

func (s *nativeActivitySink) currentTunnels() []nativeTunnelSource {
	s.tunnelMu.Lock()
	defer s.tunnelMu.Unlock()
	var current []nativeTunnelSource
	for _, list := range s.tunnels {
		for _, source := range list {
			if source.track.invalidatedAt.Load() == 0 && s.epoch(source.track.event.Email) == source.track.event.Epoch {
				current = append(current, source)
			}
		}
	}
	return current
}

func (s *nativeActivitySink) tunnelBindings() (map[string]nativeTunnelBinding, error) {
	sources := s.currentTunnels()
	bindings := map[string]nativeTunnelBinding{}
	if len(sources) == 0 {
		return bindings, nil
	}
	ids := map[int]bool{}
	for _, source := range sources {
		if source.inbound > 0 {
			ids[source.inbound] = true
		}
	}
	lookup := make([]int, 0, len(ids))
	for id := range ids {
		lookup = append(lookup, id)
	}
	if len(lookup) == 0 {
		return bindings, nil
	}
	var inbounds []model.Inbound
	if err := database.GetDB().Select("id", "tag").Where("id IN ?", lookup).Find(&inbounds).Error; err != nil {
		return nil, err
	}
	tags := map[int]string{}
	for _, inbound := range inbounds {
		tags[inbound.Id] = inbound.Tag
	}
	ambiguous := map[string]bool{}
	for _, source := range sources {
		address := activitySourceIP(source.address)
		if prefix, err := netip.ParsePrefix(source.address); err == nil && prefix.Bits() == prefix.Addr().BitLen() {
			address = activitySourceIP(prefix.Addr().String())
		}
		tag := tags[source.inbound]
		if address == "" || tag == "" {
			continue
		}
		key := tag + "\x00" + address
		track := &source.track.event
		if old, ok := bindings[key]; ok && old.ID != track.ConnectionID {
			ambiguous[key] = true
		}
		bindings[key] = nativeTunnelBinding{Email: track.Email, Epoch: track.Epoch, IP: track.IP, ID: track.ConnectionID}
	}
	for key := range ambiguous {
		delete(bindings, key)
	}
	return bindings, nil
}
