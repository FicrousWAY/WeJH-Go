// Package register 按 gbc-template 的约定集中应用的引导器、命令与 HTTP 服务注册。
// 入口 main.go 调用 command.Execute(register.Boot, register.Command, register.Server)；
// 配置目录由 kernel.Bootstrap 加载（--config，默认 conf/），之后按 Boot 中的顺序初始化资源。
package register

import (
	"github.com/zjutjh/mygo/foundation/kernel"
)

// Boot 返回引导器列表，各步骤见 resources.go。
// 失败时由各步骤自行输出原文案并退出（启动检查脚本依赖这些文案），因此都返回 nil。
func Boot() kernel.BootList {
	return kernel.BootList{
		checkConfig,
		initLogger,
		initRedis,
		initDatabase,
		initClients,
	}
} // 应用引导器列表
