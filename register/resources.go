package register

import (
	"log"
	"net"
	"time"

	"wejh-go/app/application/academic"
	"wejh-go/app/infrastructure/funnelClient"
	"wejh-go/app/infrastructure/userCenterClient"
	"wejh-go/app/infrastructure/wechatClient"
	"wejh-go/app/infrastructure/yxyClient"
	"wejh-go/config/database"
	"wejh-go/config/logger"
	"wejh-go/config/redis"

	goredis "github.com/go-redis/redis/v8"
	"github.com/zjutjh/mygo/config"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Resources 是启动时创建、供全部路由共用的连接与外部服务客户端。应用没有其他全局可变状态。
type Resources struct {
	DB         *gorm.DB
	Redis      *goredis.Client
	Funnel     *funnelClient.Client
	UserCenter *userCenterClient.Client
	Yxy        *yxyClient.Client
	Wechat     *wechatClient.Client
}

// resources 由 Boot 中的引导器依次填充，Server 启动后只读。
var resources Resources

func checkConfig() error {
	if !config.Exist("config") {
		log.Fatal("Config not found conf/config.yaml")
	}
	return nil
} // 检查 kernel 已加载 config.yaml

func initLogger() error {
	if err := logger.Init(); err != nil {
		log.Fatal(err.Error())
	}
	return nil
} // 初始化 nlog 与 zap 桥接

func initRedis() error {
	resources.Redis = redis.New()
	return nil
} // 创建 Redis 客户端

func initDatabase() error {
	resources.DB = database.New()
	return nil
} // 建立数据库连接并检查表结构版本

// initClients 创建外部服务客户端；地址与账号在启动时读取一次，运行中修改配置不会生效。
func initClients() error {
	conf := config.Pick()
	for _, key := range []string{"biz.wechat.appid", "biz.wechat.appsecret"} {
		if !conf.IsSet(key) {
			zap.L().Fatal("Config Error", zap.String("missing", key))
		}
	}
	probeInterval := conf.GetDuration("biz.zf_circuit.duration")
	if probeInterval <= 0 {
		zap.L().Fatal("Config Error", zap.String("invalid", "biz.zf_circuit.duration"))
	}
	resources.Funnel = funnelClient.New(funnelClient.Config{
		LibraryHost: conf.GetString("biz.funnel.host"),
		ZFHosts:     conf.GetStringSlice("biz.zf_circuit.apis"),
		Probe: academic.Credentials{
			StudentID:     conf.GetString("biz.zf_circuit.student_id"),
			ZFPassword:    conf.GetString("biz.zf_circuit.zf_password"),
			OauthPassword: conf.GetString("biz.zf_circuit.oauth_password"),
		},
		ProbeInterval: probeInterval,
	})
	resources.UserCenter = userCenterClient.New(conf.GetString("biz.user_center.host"))
	resources.Yxy = yxyClient.New(conf.GetString("biz.yxy.host"), resources.Redis)
	resources.Wechat = wechatClient.New(conf.GetString("biz.wechat.appid"), conf.GetString("biz.wechat.appsecret"))
	return nil
} // 创建外部服务客户端

// listenAddr 读取 http_server.addr，必须是 host:port（例如 ":8080"）；
// 缺失时不再静默监听 :80，写成 "8080" 时给出明确提示。
func listenAddr() string {
	addr := config.Pick().GetString("http_server.addr")
	if _, _, err := net.SplitHostPort(addr); addr == "" || err != nil {
		zap.L().Fatal(`Invalid http_server.addr in conf/config.yaml (expected host:port such as ":8080")`, zap.String("addr", addr), zap.Error(err))
	}
	return addr
} // 读取并校验监听地址

// shutdownTimeout 是优雅关停的总时限，与旧版相同。
const shutdownTimeout = 5 * time.Second
