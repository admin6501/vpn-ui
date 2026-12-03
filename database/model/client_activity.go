package model

// ClientConnectionActivity summarizes observations from one client IP and
// destination in a bounded retention window. Email stays on the account row.
type ClientConnectionActivity struct {
	AccountID        int    `gorm:"primaryKey;autoIncrement:false"`
	IP               string `gorm:"primaryKey"`
	Domain           string `gorm:"primaryKey"`
	Bucket           int64  `gorm:"primaryKey;autoIncrement:false;index"`
	FirstSeen        int64
	LastSeen         int64
	Connections      int64
	Completed        int64
	ConnectionMillis int64
}

// ClientActivitySession stores one authenticated connection, including its
// latest counters when the connection is still open.
type ClientActivitySession struct {
	ID                string `gorm:"primaryKey" json:"id"`
	AccountID         int    `gorm:"index:idx_activity_session_account_start,priority:1" json:"-"`
	Epoch             int64  `json:"-"`
	StartedAt         int64  `gorm:"index;index:idx_activity_session_account_start,priority:2" json:"startedAt"`
	LastSeen          int64  `json:"lastSeen"`
	EndedAt           int64  `json:"endedAt"`
	IP                string `json:"ip"`
	Tag               string `json:"tag"`
	Protocol          string `json:"protocol"`
	Upload            int64  `json:"upload"`
	Download          int64  `json:"download"`
	Observed          bool   `json:"observed,omitempty"`
	VolumeUnavailable bool   `json:"volumeUnavailable,omitempty"`
}

// ClientActivityPurge stops queued observations from recreating deleted history.
type ClientActivityPurge struct {
	ID         int `gorm:"primaryKey"`
	AccountID  int `gorm:"index"`
	Session    bool
	FromTime   int64
	BeforeTime int64
	DeletedAt  int64 `gorm:"index"`
}
