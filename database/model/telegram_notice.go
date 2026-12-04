package model

const (
	TelegramAutoRenewEnabled   = "auto_renew_enabled"
	TelegramAutoRenewCancelled = "auto_renew_cancelled"
)

// TelegramRenewalNotice is queued transactionally with the change to the account.
type TelegramRenewalNotice struct {
	ID         int
	AccountID  int `gorm:"index"`
	TelegramID int64
	Quota      int64
	Expiry     int64
	Duration   int64
	Kind       string `gorm:"not null;default:''"`
	Reserved   bool   `gorm:"not null;default:false"`
	CreatedAt  int64  `gorm:"autoCreateTime:milli;index"`
	AttemptAt  int64
}
