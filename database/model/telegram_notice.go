package model

// TelegramRenewalNotice is written in the same transaction as the new package.
type TelegramRenewalNotice struct {
	ID         int
	AccountID  int `gorm:"index"`
	TelegramID int64
	Quota      int64
	Expiry     int64
	CreatedAt  int64 `gorm:"autoCreateTime:milli;index"`
	AttemptAt  int64
}
