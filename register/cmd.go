package register

import (
	"github.com/spf13/cobra"
	"github.com/zjutjh/mygo/foundation/command"
	"github.com/zjutjh/mygo/foundation/crontab"
)

// Command 注册应用命令（gbc-template 约定）：server 子命令与默认运行器使用同一个兼容 HTTP 服务；
// cron 子命令独立运行 Cron 中登记的定时任务。业务命令以后也在这里通过 command.Add 注册。
func Command(_ *cobra.Command) {
	command.Add("server", Server)
	command.Add("cron", crontab.CommandRegister(Cron))
} // 注册应用命令
