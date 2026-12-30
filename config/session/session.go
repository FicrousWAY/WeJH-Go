// Package session 按配置挂载 Cookie 会话中间件（Redis 或内存存储）。
package session

import (
	"context"
	"strings"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/memstore"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"github.com/zjutjh/mygo/config"
	"go.uber.org/zap"
)

// secret 是 Cookie 的签名密钥，取值与旧版相同；改动会使全部现有登录失效。
var secret = []byte("secret")

// Init 按 session.driver（redis 或 memory，默认 memory）与 session.name 挂载会话中间件；
// client 是应用共用的 Redis 客户端。
func Init(r *gin.Engine, client *redis.Client) {
	conf := config.Pick()
	driver, name := "memory", "wejh-session"
	if conf.IsSet("session.driver") {
		driver = strings.ToLower(conf.GetString("session.driver"))
	}
	if conf.IsSet("session.name") {
		name = strings.ToLower(conf.GetString("session.name"))
	}
	var store sessions.Store
	switch driver {
	case "redis":
		store = redisStoreFor(client)
	case "memory":
		store = memstore.NewStore()
	default:
		zap.L().Fatal("Config Error", zap.String("session.driver", driver))
	}
	r.Use(sessions.Sessions(name, store))
} // 按配置挂载会话中间件

// redisStoreFor 创建 Redis 会话存储并在启动时确认可用（D-012：不可用时启动即失败）。
// 旧版会话固定存放在 DB 0，与 redis.db 无关（Q-003）；只有 redis.db 不为 0 时才需要单独的客户端。
func redisStoreFor(client *redis.Client) sessions.Store {
	if opt := *client.Options(); opt.DB != 0 {
		opt.DB = 0
		client = redis.NewClient(&opt)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		zap.L().Fatal("Session store init failed", zap.Error(err))
	}
	return newRedisStore(client, secret)
} // 创建 Redis 会话存储
