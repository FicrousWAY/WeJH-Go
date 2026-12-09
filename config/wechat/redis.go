package wechat

import (
	"context"
	"net"
	"wejh-go/config/redis"

	"github.com/silenceper/wechat/v2/cache"
)

func setRedis(wcCache cache.Cache) cache.Cache {

	redisOpts := &cache.RedisOpts{
		Host:        net.JoinHostPort(redis.RedisInfo.Host, redis.RedisInfo.Port),
		Database:    redis.RedisInfo.DB,
		MaxActive:   10,
		MaxIdle:     10,
		IdleTimeout: 60,
	}
	wcCache = cache.NewRedis(context.Background(), redisOpts)
	return wcCache
} // 创建微信 Redis 缓存
