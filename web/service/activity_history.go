package service

import (
	"errors"
	"time"

	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"gorm.io/gorm"
)

type ActivityHistoryFilter struct {
	UserID  int
	Through time.Time
}

func (f ActivityHistoryFilter) apply(db *gorm.DB, userColumn string) *gorm.DB {
	if f.UserID > 0 {
		db = db.Where(userColumn+" = ?", f.UserID)
	}
	if !f.Through.IsZero() {
		db = db.Where("at < ?", f.Through.AddDate(0, 0, 1).UnixMilli())
	}
	return db
}

type ActivityHistoryActor struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
}

func (ActivityService) HistoryActors(renewals bool) ([]ActivityHistoryActor, error) {
	db := database.GetDB().Model(&model.PanelLoginEvent{})
	id, name := "user_id", "username"
	if renewals {
		db = database.GetDB().Model(&model.PanelClientEvent{}).Where("kind = ?", "autoRenewed")
		id, name = "actor_id", "actor"
	}
	var rows []ActivityHistoryActor
	err := db.Where(id + " > 0").
		Select(id + " AS id, MAX(" + name + ") AS username").Group(id).
		Order("LOWER(MAX(" + name + ")), " + id).Scan(&rows).Error
	return rows, err
}

func (ActivityService) PurgeLoginEvents(filter ActivityHistoryFilter, now time.Time) error {
	if filter.UserID <= 0 && filter.Through.IsZero() {
		return errors.New("select an account or a cutoff date")
	}
	// Retention protections apply globally, regardless of the account filter.
	db := database.GetDB().Where("at < ? AND id < (SELECT id FROM panel_login_events ORDER BY id DESC LIMIT 1 OFFSET 59)",
		now.Add(-24*time.Hour).UnixMilli())
	return filter.apply(db, "user_id").Delete(&model.PanelLoginEvent{}).Error
}

func (ActivityService) PurgeRenewalEvents(filter ActivityHistoryFilter) error {
	if filter.UserID <= 0 && filter.Through.IsZero() {
		return errors.New("select an account or a cutoff date")
	}
	db := database.GetDB().Where("kind = ?", "autoRenewed")
	return filter.apply(db, "actor_id").Delete(&model.PanelClientEvent{}).Error
}
