package model

// TelegramRenewalNotice is written in the same transaction as the package activation or reservation.
type TelegramRenewalNotice struct {
	ID         int
	AccountID  int `gorm:"index"`
	TelegramID int64
	Quota      int64
	Expiry     int64
	Duration   int64
	Reserved   bool  `gorm:"not null;default:false"`
	CreatedAt  int64 `gorm:"autoCreateTime:milli;index"`
	AttemptAt  int64
}
