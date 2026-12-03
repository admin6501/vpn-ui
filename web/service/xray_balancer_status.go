package service

import (
	"context"
	"encoding/json"
	"net"
	"slices"
	"strings"
	"time"

	"github.com/mhsanaei/3x-ui/v2/xray"
)

type BalancerStatus struct {
	Tag          string                  `json:"tag"`
	Strategy     string                  `json:"strategy"`
	Members      []string                `json:"members"`
	Emergency    []string                `json:"emergency,omitempty"`
	Fallback     string                  `json:"fallback,omitempty"`
	Preferred    string                  `json:"preferred,omitempty"`
	Override     string                  `json:"override,omitempty"`
	Eligible     []string                `json:"eligible,omitempty"`
	Last         *xray.BalancerSelection `json:"last,omitempty"`
	LastBlocked  bool                    `json:"lastBlocked,omitempty"`
	RecentlyUsed bool                    `json:"recentlyUsed,omitempty"`
	Available    bool                    `json:"available"`
}

type BalancerOverview struct {
	Outbounds           []string         `json:"outbounds"`
	Balancers           []BalancerStatus `json:"balancers"`
	SelectionsAvailable bool             `json:"selectionsAvailable"`
}

func (s *XrayService) balancerRuntimeConfig() (*xray.Config, int, bool, error) {
	lock.Lock()
	if p != nil && p.IsRunning() {
		cfg, port := p.GetConfig(), p.GetAPIPort()
		lock.Unlock()
		return cfg, port, true, nil
	}
	lock.Unlock()

	template, err := s.settingService.GetXrayConfigTemplate()
	if err != nil {
		return nil, 0, false, err
	}
	var cfg xray.Config
	err = json.Unmarshal([]byte(UnwrapXrayTemplateConfig(template)), &cfg)
	return &cfg, 0, false, err
}

func (s *XrayService) BalancerStatuses(ctx context.Context) (BalancerOverview, error) {
	var result BalancerOverview
	cfg, port, running, err := s.balancerRuntimeConfig()
	if err != nil || len(cfg.RouterConfig) == 0 {
		return result, err
	}
	var routing struct{ Balancers []gatewayBalancer }
	if err := json.Unmarshal(cfg.RouterConfig, &routing); err != nil {
		return result, err
	}
	var outbounds []struct{ Tag string }
	if len(cfg.OutboundConfigs) != 0 {
		if err := json.Unmarshal(cfg.OutboundConfigs, &outbounds); err != nil {
			return result, err
		}
	}
	internal := make(map[string]bool)
	if running {
		for _, balancer := range routing.Balancers {
			switch strings.ToLower(balancer.Strategy.Type) {
			case gatewayStrategyName, "failover":
				internal[balancer.FallbackTag] = true
			}
		}
	}
	for _, outbound := range outbounds {
		if outbound.Tag != "" && !internal[outbound.Tag] {
			result.Outbounds = append(result.Outbounds, outbound.Tag)
		}
	}
	if len(routing.Balancers) == 0 {
		return result, nil
	}

	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	var api xray.XrayAPI
	var selections map[string]xray.BalancerSelection
	connected := port > 0 && api.Init(port) == nil
	if connected {
		defer api.Close()
		selections, err = api.BalancerSelections(ctx)
		result.SelectionsAvailable = err == nil
	}
	now := time.Now()
	for _, config := range routing.Balancers {
		strategy := strings.ToLower(config.Strategy.Type)
		if strategy == "" {
			strategy = "random"
		}
		state := BalancerStatus{Tag: config.Tag, Strategy: strategy, Fallback: config.FallbackTag}
		if strategy == gatewayStrategyName || strategy == "failover" {
			state.Members = config.Selector
			if !running {
				state.Members = append([]string{config.PrimaryTag}, state.Members...)
			}
		} else {
			state.Members = matchingBalancerOutbounds(config.Selector, result.Outbounds)
		}
		if strategy == gatewayStrategyName {
			settings, err := config.settings()
			if err != nil {
				return result, err
			}
			state.Emergency = settings.EmergencyTags
		}
		if internal[state.Fallback] {
			state.Fallback = ""
		}
		if selected, ok := selections[state.Tag]; ok {
			state.Last, state.LastBlocked = &selected, internal[selected.Outbound]
		}
		if connected {
			preference, err := api.BalancerPreference(ctx, state.Tag)
			state.Available = err == nil
			state.Override = preference.Override
			switch strategy {
			case gatewayStrategyName, "failover", "leastping":
				state.Preferred = preference.Override
				if state.Preferred == "" && len(preference.Targets) != 0 {
					state.Preferred = preference.Targets[0]
				}
			case "leastload":
				state.Eligible = preference.Targets
			}
		}
		result.Balancers = append(result.Balancers, state)
	}
	markLatestBalancer(result.Balancers, now)
	return result, nil
}

func markLatestBalancer(rows []BalancerStatus, now time.Time) {
	latest := -1
	tied := false
	for i := range rows {
		rows[i].RecentlyUsed = false
		if rows[i].Last == nil || rows[i].Last.At > now.UnixMilli() {
			continue
		}
		if latest < 0 || rows[i].Last.At > rows[latest].Last.At {
			latest = i
			tied = false
		} else if rows[i].Last.At == rows[latest].Last.At {
			tied = true
		}
	}
	if latest >= 0 && !tied {
		rows[latest].RecentlyUsed = rows[latest].usedRecently(now)
	}
}

func (b BalancerStatus) usedRecently(now time.Time) bool {
	return b.Last != nil && !b.LastBlocked &&
		b.Last.At > now.Add(-30*time.Second).UnixMilli() && b.Last.At <= now.UnixMilli()
}

func matchingBalancerOutbounds(selectors, outbounds []string) []string {
	var members []string
	for _, tag := range outbounds {
		for _, selector := range selectors {
			if strings.HasPrefix(tag, selector) {
				members = append(members, tag)
				break
			}
		}
	}
	slices.Sort(members)
	return members
}

// Add RoutingService only to an existing loopback API. Custom listener
// configurations stay in control of which services they expose.
func enableLocalBalancerStatus(cfg *xray.Config) {
	var api map[string]json.RawMessage
	if json.Unmarshal(cfg.API, &api) != nil || api == nil {
		return
	}
	var listen string
	if json.Unmarshal(api["listen"], &listen) == nil && listen != "" {
		host, _, err := net.SplitHostPort(listen)
		if err != nil || !net.ParseIP(host).IsLoopback() {
			return
		}
	}
	var routing struct{ Balancers []json.RawMessage }
	if json.Unmarshal(cfg.RouterConfig, &routing) != nil || len(routing.Balancers) == 0 {
		return
	}
	for _, inbound := range cfg.InboundConfigs {
		if inbound.Tag != "api" {
			continue
		}
		var address string
		if json.Unmarshal(inbound.Listen, &address) != nil || !net.ParseIP(address).IsLoopback() {
			return
		}
		var services []string
		if raw := api["services"]; len(raw) != 0 && json.Unmarshal(raw, &services) != nil {
			return
		}
		if !slices.Contains(services, "RoutingService") {
			api["services"], _ = json.Marshal(append(services, "RoutingService"))
			cfg.API, _ = json.Marshal(api)
		}
		return
	}
}
