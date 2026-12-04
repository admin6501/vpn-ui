package service

import (
	"errors"
	"reflect"
	"sort"
	"time"

	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"github.com/mhsanaei/3x-ui/v2/logger"
	"github.com/mhsanaei/3x-ui/v2/util/common"
	"github.com/mhsanaei/3x-ui/v2/xray"
	"gorm.io/gorm"
)

func (s *AccountService) SetAutoRenew(email string, enabled bool, audit ...database.AccountAudit) error {
	return s.ConfigureAutoRenew(email, enabled, nil, audit...)
}

const (
	MaxAutoRenewLimit = 10000
	maxAutoRenewQuota = 1<<53 - 1 // bytes, matching the browser's largest exact integer
)

var ErrInvalidAutoRenewLimit = errors.New("invalid automatic renewal limit")

func (s *AccountService) ConfigureAutoRenew(email string, enabled bool, limit *int, audit ...database.AccountAudit) error {
	return s.ConfigureAutoRenewPlan(email, enabled, limit, nil, audit...)
}

type AutoRenewPlan struct {
	Quota, Duration *int64
	ResetCount      bool
}

func (s *AccountService) ConfigureAutoRenewPlan(email string, enabled bool, limit *int, plan *AutoRenewPlan, audit ...database.AccountAudit) error {
	if plan != nil && ((plan.Quota != nil && (*plan.Quota < 0 || *plan.Quota > maxAutoRenewQuota)) || (plan.Duration != nil && (*plan.Duration < 0 || *plan.Duration > maxRenewalDuration))) {
		return common.NewError("invalid automatic renewal quota or period")
	}
	if limit != nil && (*limit < 0 || *limit > MaxAutoRenewLimit) {
		return ErrInvalidAutoRenewLimit
	}
	actorID := 0
	if len(audit) > 0 {
		actorID = audit[0].ActorID
	}
	return database.AccountAuditTransaction(database.GetDB(), func(tx *gorm.DB) error {
		account, err := s.GetAccountByEmailTx(tx, email)
		if err != nil {
			return err
		}
		if account == nil {
			return gorm.ErrRecordNotFound
		}
		confirmReservation := enabled && plan != nil && (plan.Quota != nil || plan.Duration != nil)
		effectivePlan := plan
		if effectivePlan == nil {
			effectivePlan = &AutoRenewPlan{Quota: account.AutoRenewQuota, Duration: account.AutoRenewDuration}
		}
		if enabled {
			if _, _, err := effectivePlan.PackageFor(account); err != nil {
				return err
			}
			if account.TotalGB <= 0 && account.ExpiryTime == 0 {
				return common.NewError("automatic renewal requires a current quota or expiration")
			}
		}
		newLimit := account.AutoRenewLimit
		if limit != nil {
			newLimit = *limit
		}
		count := account.AutoRenewCount
		if effectivePlan.ResetCount {
			count = 0
		}
		active := enabled && (newLimit == 0 || count < newLimit)
		reservedAt := account.AutoRenewReservedAt
		reservationChanged := confirmReservation && (reservedAt == 0 ||
			!reflect.DeepEqual(account.AutoRenewQuota, effectivePlan.Quota) ||
			!reflect.DeepEqual(account.AutoRenewDuration, effectivePlan.Duration))
		if !active || (plan != nil && !confirmReservation) {
			reservedAt = 0
		} else if reservationChanged {
			reservedAt = time.Now().UnixMilli()
		}
		result := tx.Exec(`UPDATE accounts SET auto_renew=?,auto_renew_limit=?,auto_renew_count=?,
			auto_renew_actor_id=CASE WHEN ? THEN COALESCE(NULLIF(?,0), auto_renew_actor_id) ELSE 0 END,
			auto_renew_quota=?, auto_renew_duration=?, auto_renew_reserved_at=?
			WHERE id=? AND (auto_renew<>? OR auto_renew_limit<>? OR auto_renew_count<>? OR auto_renew_quota IS NOT ? OR auto_renew_duration IS NOT ? OR auto_renew_reserved_at<>?)`,
			active, newLimit, count, active, actorID, effectivePlan.Quota, effectivePlan.Duration, reservedAt,
			account.Id, active, newLimit, count, effectivePlan.Quota, effectivePlan.Duration, reservedAt)
		if result.Error != nil || result.RowsAffected == 0 || account.TgID <= 0 || account.TelegramConnectedAt <= 0 {
			return result.Error
		}
		notice := model.TelegramRenewalNotice{AccountID: account.Id, TelegramID: account.TgID}
		switch {
		case account.AutoRenew && !active:
			notice.Kind = model.TelegramAutoRenewCancelled
		case confirmReservation && active && (reservationChanged || !account.AutoRenew):
			quota, period, err := effectivePlan.PackageFor(account)
			if err != nil {
				return err
			}
			notice.Quota, notice.Duration, notice.Reserved = quota, period, true
		case !account.AutoRenew && active:
			notice.Kind = model.TelegramAutoRenewEnabled
		default:
			return nil
		}
		return tx.Create(&notice).Error
	}, audit...)
}

func renewalDepleted(traffic *xray.ClientTraffic, now int64) bool {
	return (traffic.ExpiryTime > 0 && traffic.ExpiryTime <= now) ||
		(traffic.Total > 0 && traffic.Up >= traffic.Total-traffic.Down)
}

// RenewDueAccounts rechecks eligibility and billing inside each transaction.
// The account's Enable represents manual intent; traffic.Enable may already be
// false from depletion and must not prevent a permitted renewal.
func (s *AccountService) RenewDueAccounts() ([]int, error) {
	db := database.GetDB()
	now := time.Now().UnixMilli()
	var ids []int
	err := db.Model(&model.Account{}).
		Joins("JOIN client_traffics t ON LOWER(TRIM(t.email)) = LOWER(TRIM(accounts.email))").
		Where("accounts.auto_renew = ? AND accounts.enable = ? AND accounts.representative_blocked = ?", true, true, false).
		Where("(accounts.auto_renew_limit = 0 OR accounts.auto_renew_count < accounts.auto_renew_limit)").
		Where("(t.expiry_time > 0 AND t.expiry_time <= ?) OR (t.total > 0 AND t.up >= t.total-t.down)", now).
		Order("accounts.id").Pluck("accounts.id", &ids).Error
	if err != nil {
		return nil, err
	}
	touched := map[int]bool{}
	for _, id := range ids {
		var inbounds []int
		err := database.SnapshotTransaction(db, func(tx *gorm.DB) error {
			var account model.Account
			if err := tx.First(&account, id).Error; err != nil {
				return err
			}
			if !account.AutoRenew || !account.Enable || account.RepresentativeBlocked ||
				(account.AutoRenewLimit > 0 && account.AutoRenewCount >= account.AutoRenewLimit) {
				return nil
			}
			var traffic xray.ClientTraffic
			if err := tx.Where("LOWER(TRIM(email)) = ?", accountKey(account.Email)).First(&traffic).Error; err != nil {
				return err
			}
			if !renewalDepleted(&traffic, now) {
				return nil
			}

			// A representative's plan must use the same transactional quota ledger
			// as their manual renewal, regardless of who enabled the switch.
			var ownership model.ResellerClient
			owner := &model.User{}
			err := tx.Where("LOWER(TRIM(email)) = ?", accountKey(account.Email)).First(&ownership).Error
			if err == nil {
				if err = tx.First(owner, ownership.UserId).Error; err != nil {
					return err
				}
				if !owner.Enable {
					return nil
				}
				owner.IsReseller = true
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}

			inbounds, err = s.renewAccountTx(tx, owner, &account, &traffic, nil, now, true)
			return err
		})
		if err != nil {
			// A failed or unaffordable renewal has no partial billing/usage effects.
			if !errors.Is(err, ErrInsufficientBalance) && !errors.Is(err, ErrRenewalDurationUnknown) && !errors.Is(err, gorm.ErrRecordNotFound) {
				logger.Warning("automatic client renewal:", err)
			}
			continue
		}
		for _, inbound := range inbounds {
			touched[inbound] = true
		}
	}
	out := make([]int, 0, len(touched))
	for id := range touched {
		out = append(out, id)
	}
	sort.Ints(out)
	if len(out) > 0 {
		MarkSpeedLimitsDirty()
		RequestAdmissionRefresh()
	}
	return out, nil
}
