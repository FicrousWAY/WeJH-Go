package redis

import (
	"net"

	"github.com/go-redis/redis/v8"
)

type redisConfig struct {
	Host     string
	Port     string
	DB       int
	Password string
}

var RedisClient *redis.Client
var RedisInfo redisConfig

func Init() {
	info := getConfig()

	RedisClient = redis.NewClient(&redis.Options{
		Addr:     net.JoinHostPort(info.Host, info.Port), // IPv6 地址需要方括号
		Password: info.Password,
		DB:       info.DB,
	})
	RedisInfo = info
} // 创建全局 Redis 客户端
