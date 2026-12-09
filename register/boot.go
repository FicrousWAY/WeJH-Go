// Package register 按 gbc-template 的约定集中应用的引导器、命令与 HTTP 服务注册。
// 入口 main.go 调用 command.Execute(register.Boot, register.Command, register.Server)；
// 配置目录由 kernel.Bootstrap 加载（--config，默认 conf/），之后按 Boot 中的顺序初始化资源。
package register

import (
	"log"

	"wejh-go/app/utils/circuitBreaker"
	"wejh-go/config/api/funnelApi"
	"wejh-go/config/api/userCenterApi"
	"wejh-go/config/api/yxyApi"
	"wejh-go/config/config"
	"wejh-go/config/database"
	"wejh-go/config/logger"
	"wejh-go/config/redis"
	"wejh-go/config/wechat"

	"github.com/zjutjh/mygo/foundation/kernel"
)

// Boot 返回引导器列表，顺序与旧版 main.go 完全一致。
// 每个引导器包装原有的 Init：失败时仍由原 Init 自行输出原文案并退出（启动检查脚本依赖这些文案），因此都返回 nil。
func Boot() kernel.BootList {
	return kernel.BootList{
		attachConfig,
		loadHosts,
		initLogger,
		initRedis,
		initDatabase,
		initCircuitBreaker,
		initWechat,
	}
} // 应用引导器列表

func attachConfig() error {
	config.Attach()
	return nil
} // 取用 kernel 已加载的配置

func loadHosts() error {
	yxyApi.Load()
	funnelApi.Load()
	userCenterApi.Load()
	return nil
} // 读取外部服务地址（启动时读取一次）

func initLogger() error {
	if err := logger.Init(); err != nil {
		log.Fatal(err.Error())
	}
	return nil
} // 初始化 nlog 与 zap 桥接

func initRedis() error {
	redis.Init()
	return nil
} // 初始化 Redis 客户端

func initDatabase() error {
	database.Init()
	return nil
} // 初始化数据库连接并检查表结构版本

func initCircuitBreaker() error {
	circuitBreaker.Init()
	return nil
} // 初始化熔断器

func initWechat() error {
	wechat.Init()
	return nil
} // 初始化微信小程序客户端
