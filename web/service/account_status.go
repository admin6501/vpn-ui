package service

import (
	"errors"
	"time"

	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"github.com/mhsanaei/3x-ui/v2/xray"
	"gorm.io/gorm"
)

var ErrAccountStatusExhausted = errors.New("the account has no remaining allowance")

// SetAccountStatus changes the account and projects it onto all its memberships.
// The inbound credentials, membership switches, and group assignments stay intact.
func (s *AccountService) SetAccountStatus(user *model.User, email, op string, audit database.AccountAudit) ([]int, error) {
	if user == nil || !user.Enable {
		return nil, gorm.ErrRecordNotFound
	}
	var touched []int
	err := database.AccountAuditTransaction(database.GetDB(), func(tx *gorm.DB) error {
		account, err := s.GetAccountByEmailTx(tx, email)
		if err != nil {
			return err
		}
		if account == nil {
			return gorm.ErrRecordNotFound
		}
		freeze := op == "freeze" || op == "unfreeze"
		if err := checkAccountStatusAccess(tx, user, account, freeze); err != nil {
			return err
		}
		traffic := xray.ClientTraffic{Total: account.TotalGB, ExpiryTime: account.ExpiryTime, Enable: account.Enable}
		if err := tx.Where("LOWER(TRIM(email)) = ?", accountKey(account.Email)).First(&traffic).Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		now := time.Now().UnixMilli()
		enabled, expiry := op == "enable", traffic.ExpiryTime
		if freeze {
			if op == "freeze" && expiry > 0 && expiry <= now {
				return ErrAccountStatusExhausted
			}
			state := map[string]any{"enable": account.Enable, "expiryTime": expiry}
			if !applyBulkClientOp(state, BulkClientUpdateRequest{Op: op}, now) {
				return nil
			}
			enabled, expiry = state["enable"].(bool), bulkNumToInt64(state["expiryTime"])
		}
		if enabled && (user.IsReseller || (freeze && user.IsRepresentativeAccount())) {
			profile, err := (&ResellerService{}).profileForDB(tx, user.Id)
			if err != nil {
				return err
			}
			if account.RepresentativeBlocked || renewalDepleted(&traffic, now) ||
				(traffic.Total <= 0 && !profile.ConsumptionBased && !profile.Unlimited) {
				return ErrAccountStatusExhausted
			}
		}
		if err := tx.Model(account).Updates(map[string]any{
			"enable": enabled, "expiry_time": expiry, "imported_reset_disabled": !enabled,
		}).Error; err != nil {
			return err
		}
		if err := tx.Model(&xray.ClientTraffic{}).Where("LOWER(TRIM(email)) = ?", accountKey(account.Email)).
			Updates(map[string]any{"enable": enabled && !account.RepresentativeBlocked, "expiry_time": expiry}).Error; err != nil {
			return err
		}
		touched, err = s.ProjectAccount(tx, account.Id)
		return err
	}, audit)
	if err == nil && len(touched) > 0 {
		MarkSpeedLimitsDirty()
		RequestAdmissionRefresh()
	}
	return touched, err
}

func checkAccountStatusAccess(tx *gorm.DB, user *model.User, account *model.Account, freeze bool) error {
	if user.IsPanelOwner || user.IsSuperAdmin {
		return nil
	}
	if freeze || user.IsReseller {
		var matches int64
		err := tx.Table("accounts a").Where("a.id = ? AND "+database.ActivityOwnerSQL+" = ?", account.Id, user.Id).Count(&matches).Error
		if err == nil && matches == 0 {
			return gorm.ErrRecordNotFound
		}
		return err
	}
	allowed, err := canAccessClientEmail(tx, account.Email, user.Id)
	if err == nil && !allowed {
		return gorm.ErrRecordNotFound
	}
	return err
}
