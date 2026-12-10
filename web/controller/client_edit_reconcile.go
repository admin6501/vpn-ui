package controller

import (
	"reflect"
	"slices"
	"sync"

	"github.com/mhsanaei/3x-ui/v2/database/model"
)

type clientEditReconciliation struct {
	mu          sync.Mutex
	apply       sync.Mutex
	inbounds    []int
	needRestart bool
	running     bool
}

// EnableClientEditReconciliation enables the queue drained by the panel's runtime
// scheduler. Install it before the router starts serving requests.
func (a *APIController) EnableClientEditReconciliation() func() {
	inbounds := a.inboundController
	queue := &clientEditReconciliation{}
	inbounds.clientEdits = queue
	return func() {
		queue.mu.Lock()
		if queue.running || len(queue.inbounds) == 0 {
			queue.mu.Unlock()
			return
		}
		ids, restart := queue.inbounds, queue.needRestart
		queue.inbounds, queue.needRestart, queue.running = nil, false, true
		queue.mu.Unlock()
		defer func() {
			queue.mu.Lock()
			queue.running = false
			queue.mu.Unlock()
		}()

		inbounds.reconcileForInbounds(ids, restart)
	}
}

func (a *InboundController) reconcileClientEdit(ids []int, restart bool, before, after *model.Account, previous []int, membershipKnown bool) {
	queue := a.clientEdits
	if membershipKnown && len(ids) != 0 && rateOnlyClientEdit(before, after) {
		current, err := accountService.InboundIdsForEmail(after.Email)
		slices.Sort(current)
		slices.Sort(previous)
		slices.Sort(ids)
		if err == nil && slices.Equal(previous, current) && slices.Equal(ids, current) {
			// Client rates are projected into the existing sidecar. Admission
			// and protocol daemons only need reconciliation when other fields
			// or memberships change.
			return
		}
	}
	if queue != nil && membershipKnown && len(ids) != 0 && nonRestrictiveClientEdit(before, after) {
		current, err := accountService.InboundIdsForEmail(after.Email)
		// Check the committed set and every touched inbound. An edit that repaired
		// an orphaned entry must still apply that removal before replying.
		slices.Sort(current)
		slices.Sort(previous)
		if err == nil && slices.Equal(current, previous) && len(ids) == len(current) {
			slices.Sort(ids)
			if slices.Equal(ids, current) {
				queue.mu.Lock()
				queue.inbounds = unionInboundIds(queue.inbounds, ids)
				queue.needRestart = queue.needRestart || restart
				queue.mu.Unlock()
				return
			}
		}
	}
	a.reconcileForInbounds(ids, restart)
}

// Only metadata, increased quota, and extended validity are safe to reconcile
// after sending the save response. Zero means unlimited. Negative expiry is a
// deferred duration, and changing to or from it is kept on the synchronous path.
func nonRestrictiveClientEdit(before, after *model.Account) bool {
	if before == nil || after == nil {
		return false
	}
	old, new := *before, *after
	if old.TotalGB != new.TotalGB && (old.TotalGB <= 0 || (new.TotalGB != 0 && new.TotalGB < old.TotalGB)) {
		return false
	}
	if old.ExpiryTime != new.ExpiryTime && (old.ExpiryTime <= 0 || (new.ExpiryTime != 0 && new.ExpiryTime < old.ExpiryTime)) {
		return false
	}
	old.TotalGB, old.ExpiryTime, old.RenewalDuration = new.TotalGB, new.ExpiryTime, new.RenewalDuration
	old.UpdatedAt, old.Comment, old.SubID, old.TgID = new.UpdatedAt, new.Comment, new.SubID, new.TgID
	return reflect.DeepEqual(old, new)
}

func rateOnlyClientEdit(before, after *model.Account) bool {
	if before == nil || after == nil {
		return false
	}
	old, next := *before, *after
	if reflect.DeepEqual(old.SpeedLimitDown, next.SpeedLimitDown) && reflect.DeepEqual(old.SpeedLimitUp, next.SpeedLimitUp) {
		return false
	}
	old.SpeedLimitDown, old.SpeedLimitUp, old.UpdatedAt = next.SpeedLimitDown, next.SpeedLimitUp, next.UpdatedAt
	return reflect.DeepEqual(old, next)
}
