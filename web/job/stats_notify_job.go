package job

import (
	"github.com/mhsanaei/3x-ui/v2/web/service"
)

// LoginStatus represents the status of a login attempt.
type LoginStatus byte

const (
	LoginSuccess LoginStatus = 1 // Successful login
	LoginFail    LoginStatus = 0 // Failed login attempt
)

// StatsNotifyJob sends periodic database backups via Telegram bot.
type StatsNotifyJob struct {
	tgbotService service.Tgbot
}

// NewStatsNotifyJob creates a new statistics notification job instance.
func NewStatsNotifyJob() *StatsNotifyJob {
	return new(StatsNotifyJob)
}

// Run sends the scheduled database backup via Telegram.
func (j *StatsNotifyJob) Run() {
	j.tgbotService.SendReport()
}
