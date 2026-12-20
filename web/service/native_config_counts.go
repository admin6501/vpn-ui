package service

import (
	"encoding/json"
	"fmt"

	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
)

type nativeConfigField struct {
	key, name string
	protocol  model.Protocol
	count     int
}

func nativeConfigFields(counts model.NativeConfigCounts) [3]nativeConfigField {
	return [3]nativeConfigField{
		{"wireguardConfigs", "WireGuard", model.WGC, counts.WireGuardConfigs},
		{"amneziawgConfigs", "AmneziaWG", model.AWG, counts.AmneziaWGConfigs},
		{"greConfigs", "GRE", model.GRE, counts.GREConfigs},
	}
}

func validateNativeConfigCounts(counts model.NativeConfigCounts, deviceLimit *int) error {
	for _, field := range nativeConfigFields(counts) {
		if field.count < 0 || field.count > maxUserLimit {
			return fmt.Errorf("%s config count must be between 1 and %d, or left blank for one", field.name, maxUserLimit)
		}
		if deviceLimit != nil && *deviceLimit > 0 && field.count > *deviceLimit {
			return fmt.Errorf("%s config count (%d) exceeds the client device limit (%d)", field.name, field.count, *deviceLimit)
		}
	}
	return nil
}

func nativeConfigSlots(client map[string]json.RawMessage, field string, inboundLimit *int) int {
	var requested int
	_ = json.Unmarshal(client[field], &requested)
	var limit int
	_ = json.Unmarshal(client["userLimitOverride"], &limit)
	return boundedNativeConfigSlots(requested, limit, inboundLimit)
}

// Keep already-issued legacy keys working while exposing one default profile.
func nativeProvisionedSlots(client map[string]json.RawMessage, field string, inboundLimit *int, existing int) int {
	if _, configured := client[field]; configured || existing <= 1 {
		return nativeConfigSlots(client, field, inboundLimit)
	}
	var limit int
	_ = json.Unmarshal(client["userLimitOverride"], &limit)
	return boundedNativeConfigSlots(existing, limit, inboundLimit)
}

func boundedNativeConfigSlots(requested, deviceLimit int, inboundLimit *int) int {
	capacity := wgcEffectiveK(inboundLimit)
	if deviceLimit > 0 {
		capacity = min(capacity, deviceLimit)
	}
	return min(max(requested, 1), capacity)
}

// ValidateNativeConfigMemberships checks the inbound address capacity before a client write.
func ValidateNativeConfigMemberships(settings string, inboundIDs []int) error {
	var payload struct {
		Clients []model.Client `json:"clients"`
	}
	if err := json.Unmarshal([]byte(settings), &payload); err != nil {
		return err
	}
	for _, client := range payload.Clients {
		if err := validateNativeConfigCounts(client.NativeConfigCounts, client.UserLimitOverride); err != nil {
			return err
		}
	}
	if len(inboundIDs) == 0 {
		return nil
	}
	var inbounds []model.Inbound
	if err := database.GetDB().Where("id IN ? AND protocol IN ?", inboundIDs, []model.Protocol{model.WGC, model.WireGuard, model.AWG, model.GRE}).Find(&inbounds).Error; err != nil {
		return err
	}
	for _, inbound := range inbounds {
		for _, client := range payload.Clients {
			if err := validateNativeConfigForInbound(&inbound, client.NativeConfigCounts); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateNativeConfigForInbound(inbound *model.Inbound, counts model.NativeConfigCounts) error {
	for _, field := range nativeConfigFields(counts) {
		if field.count <= 1 || (inbound.Protocol != field.protocol && !(inbound.Protocol == model.WireGuard && field.protocol == model.WGC)) {
			continue
		}
		var raw map[string]json.RawMessage
		if err := json.Unmarshal([]byte(inbound.Settings), &raw); err != nil {
			return err
		}
		capacity := wgcEffectiveK(userLimitPtrFromRaw(raw))
		if field.count > capacity {
			return fmt.Errorf("%s config count (%d) exceeds the device capacity (%d) of %s", field.name, field.count, capacity, inbound.Remark)
		}
	}
	return nil
}
