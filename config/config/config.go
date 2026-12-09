package config

import (
	"log"
	"net"

	"github.com/spf13/viper"
	mygoconfig "github.com/zjutjh/mygo/config"
)

// Dir 是 mygo 配置目录（与 gbc 模板一致，默认作用域为 Dir/config.yaml）。
const Dir = "conf/"

// Config 是 mygo 默认配置作用域的 viper 实例；旧代码继续通过它按新键名读取配置。
var Config *viper.Viper

// Attach 在 mygo 配置加载之后（kernel.Bootstrap 或 Boot）取用默认作用域并开启文件监听；
// 缺少 conf/config.yaml 时与旧版一样 log.Fatal。
func Attach() {
	if !mygoconfig.Exist("config") {
		log.Fatal("Config not found ", Dir+"config.yaml")
	}
	Config = mygoconfig.Pick()
	Config.WatchConfig() // 自动将配置读入Config变量
} // 取用已加载的配置

// Boot 供不经过 kernel 引导的测试与工具使用：加载 Dir 目录后 Attach（与旧版 init() 等价）。
// 应用本身由 register.Boot 在 kernel.Bootstrap 加载配置后调用 Attach，不能再调用 Boot（mygo 配置只能加载一次）。
func Boot() {
	if err := mygoconfig.Boot(Dir); err != nil {
		log.Fatal("Config not found", err)
	}
	Attach()
} // 加载并取用配置

// RedisEndpoint 读取 redis.addrs[0] / redis.db / redis.password，未设置时沿用旧版默认值 localhost:6379、DB 0、空口令。
func RedisEndpoint() (host, port string, db int, password string) {
	host, port = "localhost", "6379"
	if addrs := Config.GetStringSlice("redis.addrs"); len(addrs) > 0 && addrs[0] != "" {
		if h, p, err := net.SplitHostPort(addrs[0]); err == nil {
			host, port = h, p
		} else {
			host = addrs[0]
		}
	}
	if Config.IsSet("redis.db") {
		db = Config.GetInt("redis.db")
	}
	if Config.IsSet("redis.password") {
		password = Config.GetString("redis.password")
	}
	return host, port, db, password
} // 读取 Redis 连接参数
