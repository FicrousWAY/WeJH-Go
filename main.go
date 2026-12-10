package main

import (
	"time"

	"wejh-go/register"

	"github.com/zjutjh/mygo/foundation/command"
)

// main 按 gbc-template 的入口约定启动：kernel.Bootstrap 加载 --config 指定的配置目录（默认 conf/），
// 依次执行 register.Boot 中的引导器，然后运行默认命令（兼容 HTTP 服务）。
//
//	@title					WeJH-Go 旧版兼容接口
//	@version				1.0
//	@description.markdown
//	@BasePath				/api
func main() {
	time.Local = time.FixedZone("CST", 8*3600)
	command.Execute(register.Boot, register.Command, register.Server)
} // 应用入口
