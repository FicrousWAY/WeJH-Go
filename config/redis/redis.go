// Package redis 按 conf/config.yaml 的 redis 段创建应用共用的 Redis 客户端。
package redis

import (
	"net"

	"github.com/go-redis/redis/v8"
	"github.com/zjutjh/mygo/config"
)

// New 创建 Redis 客户端；连接在首次使用时建立。
func New() *redis.Client {
	return redis.NewClient(Options())
} // 创建 Redis 客户端

// Options 读取 redis.addrs[0] / redis.db / redis.password，未设置时沿用旧版默认值 localhost:6379、DB 0、空口令。
func Options() *redis.Options {
	conf := config.Pick()
	host, port := "localhost", "6379"
	if addrs := conf.GetStringSlice("redis.addrs"); len(addrs) > 0 && addrs[0] != "" {
		if h, p, err := net.SplitHostPort(addrs[0]); err == nil {
			host, port = h, p
		} else {
			host = addrs[0]
		}
	}
	return &redis.Options{
		Addr:     net.JoinHostPort(host, port), // IPv6 地址需要方括号
		DB:       conf.GetInt("redis.db"),
		Password: conf.GetString("redis.password"),
	}
} // 读取 Redis 连接参数
