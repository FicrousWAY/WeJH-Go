package session

import (
	"net"

	"github.com/gin-contrib/sessions"
	sessionRedis "github.com/gin-contrib/sessions/redis"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type redisConfig struct {
	Host     string
	Port     string
	DB       int
	Password string
}

func setRedis(r *gin.Engine, name string) {
	Info := getRedisConfig()
	// sessions v1.0.4 起 NewStore 增加 username 参数；旧版不使用 Redis ACL 用户名，传空字符串保持原连接方式。
	store, err := sessionRedis.NewStore(10, "tcp", net.JoinHostPort(Info.Host, Info.Port), "", Info.Password, []byte("secret"))
	if err != nil {
		// 旧版忽略该错误，得到 nil store 后每个请求都会 panic（HTTP 500）；按 D-012 改为启动即失败。
		zap.L().Fatal("Session store init failed", zap.Error(err))
	}
	r.Use(sessions.Sessions(name, store))
} // 挂载 Redis 会话中间件
