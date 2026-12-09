package register

import (
	"github.com/robfig/cron/v3"
)

// CronWithHTTPServer 登记随 HTTP 服务一起运行的定时任务（gbc-template 约定，可用 gbc cron 生成任务后在此登记）。
// 目前没有任务。只有登记了任务时，Server 才会启动伴生的 cron（见 hasCompanionJobs）。
func CronWithHTTPServer(c *cron.Cron) {
	// c.AddJob("* * * * * *", cron.XXXJob{})
} // 登记随 HTTP 服务运行的定时任务

// Cron 登记独立运行的定时任务（app cron 子命令，gbc-template 约定）。目前没有任务。
func Cron(c *cron.Cron) {
	// c.AddJob("* * * * * *", cron.XXXJob{})
} // 登记独立运行的定时任务

// hasCompanionJobs 判断 CronWithHTTPServer 是否登记了任务。
// mygo crontab.Run 启动时会打开 ./logs/cron.log，失败即退出进程；日志写到 stdout、没有 ./logs 目录的部署
// 不能无条件启动它，因此没有任务时不启动伴生 cron，HTTP 服务的运行与旧版完全一致。
func hasCompanionJobs() bool {
	c := cron.New(cron.WithSeconds())
	CronWithHTTPServer(c)
	return len(c.Entries()) > 0
} // 是否有伴生定时任务
