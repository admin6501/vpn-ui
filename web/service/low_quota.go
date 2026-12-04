package service

import (
	"time"

	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"gorm.io/gorm"
)

type ClientThresholdRow struct {
	ID         int    `json:"id"`
	Email      string `json:"email"`
	Comment    string `json:"comment,omitempty"`
	Remaining  int64  `json:"remaining"`
	ExpiryTime int64  `json:"expiryTime,omitempty"`
}

const lowQuotaRemainingSQL = "t.total-COALESCE(t.up,0)-COALESCE(t.down,0)"

func lowQuotaClients(user *model.User) *gorm.DB {
	return scopeThresholdClients(lowQuotaQuery(time.Now()), user)
}

func lowQuotaQuery(now time.Time) *gorm.DB {
	return database.GetDB().Table("accounts a").
		Joins("JOIN client_traffics t ON LOWER(TRIM(t.email))=LOWER(TRIM(a.email))").
		Where("a.enable AND NOT a.representative_blocked AND t.total>0 AND "+lowQuotaRemainingSQL+">0 AND "+lowQuotaRemainingSQL+"<?", 1<<30).
		Where("(t.expiry_time<=0 OR t.expiry_time>?)", now.UnixMilli())
}

const thresholdExpirySQL = "COALESCE(t.expiry_time,a.expiry_time)"

func scopeThresholdClients(query *gorm.DB, user *model.User) *gorm.DB {
	return query.Where(database.ActivityOwnerSQL+"=?", user.Id)
}

func lowValidityClients(user *model.User, now time.Time) *gorm.DB {
	return scopeThresholdClients(lowValidityQuery(now), user)
}

func lowValidityQuery(now time.Time) *gorm.DB {
	return database.GetDB().Table("accounts a").
		Joins("LEFT JOIN client_traffics t ON LOWER(TRIM(t.email))=LOWER(TRIM(a.email))").
		Where("a.enable AND NOT a.representative_blocked").
		Where(thresholdExpirySQL+">? AND "+thresholdExpirySQL+"<=?", now.UnixMilli(), now.Add(24*time.Hour).UnixMilli()).
		Where("(COALESCE(t.total,a.total_gb)<=0 OR COALESCE(t.total,a.total_gb)>COALESCE(t.up,0)+COALESCE(t.down,0))")
}

func (ActivityService) LowQuotaNotice(user *model.User) (ActivityNotice, error) {
	if !user.Can(model.PermAccessInbounds) || user.LowQuotaNoticesDisabled {
		return ActivityNotice{Names: []string{}}, nil
	}
	return clientThresholdNotice(lowQuotaClients(user), lowQuotaRemainingSQL)
}

func (ActivityService) LowValidityNotice(user *model.User) (ActivityNotice, error) {
	if !user.Can(model.PermAccessInbounds) || user.LowValidityNoticesDisabled {
		return ActivityNotice{Names: []string{}}, nil
	}
	return clientThresholdNotice(lowValidityClients(user, time.Now()), thresholdExpirySQL)
}

func clientThresholdNotice(query *gorm.DB, order string) (ActivityNotice, error) {
	result := ActivityNotice{Names: []string{}}
	if err := query.Session(&gorm.Session{}).Count(&result.Count).Error; err != nil || result.Count == 0 {
		return result, err
	}
	result.Through = 1 // the badge is dismissed for this login, independently of its count
	err := query.Order(order).Limit(8).Pluck("a.email", &result.Names).Error
	return result, err
}

func (ActivityService) LowQuotaClients(user *model.User, before int64) ([]ClientThresholdRow, error) {
	return clientThresholdRows(user, time.Now(), false, before, ActivityPageSize+1)
}

func (ActivityService) LowValidityClients(user *model.User, before int64) ([]ClientThresholdRow, error) {
	return clientThresholdRows(user, time.Now(), true, before, ActivityPageSize+1)
}

// A zero limit exports every matching row in the same order as the panel pages.
func clientThresholdRows(user *model.User, now time.Time, validity bool, before int64, limit int) ([]ClientThresholdRow, error) {
	if !user.Can(model.PermAccessInbounds) {
		return nil, nil
	}
	query := lowQuotaQuery(now).Select("a.id,a.email,a.comment," + lowQuotaRemainingSQL + " AS remaining")
	if validity {
		query = lowValidityQuery(now).Select("a.id,a.email,a.comment," + thresholdExpirySQL + " AS expiry_time")
	}
	query = scopeThresholdClients(query, user).Order("a.id DESC")
	if before > 0 {
		query = query.Where("a.id<?", before)
	}
	if limit > 0 {
		query = query.Limit(limit)
	}
	var rows []ClientThresholdRow
	err := query.Scan(&rows).Error
	return rows, err
}

func (ActivityService) SetLowQuotaNotices(user *model.User, enabled bool) error {
	return database.GetDB().Model(&model.User{}).Where("id=?", user.Id).UpdateColumn("low_quota_notices_disabled", !enabled).Error
}

func (ActivityService) SetLowValidityNotices(user *model.User, enabled bool) error {
	return database.GetDB().Model(&model.User{}).Where("id=?", user.Id).UpdateColumn("low_validity_notices_disabled", !enabled).Error
}
