package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os/signal"
	"sync"
	"syscall"
	"time"
	"wejh-go/app/midwares"
	"wejh-go/app/utils/circuitBreaker"
	"wejh-go/config/config"
	"wejh-go/config/database"
	"wejh-go/config/logger"
	"wejh-go/config/redis"
	"wejh-go/config/router"
	"wejh-go/config/session"
	"wejh-go/config/wechat"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	time.Local = time.FixedZone("CST", 8*3600)

	if err := logger.Init(); err != nil {
		log.Fatal(err.Error())
	}
	redis.Init()
	database.Init()
	circuitBreaker.Init()
	wechat.Init()

	r := gin.Default()
	r.Use(cors.Default())
	r.Use(midwares.ErrHandler())
	r.NoMethod(midwares.HandleNotFound)
	r.NoRoute(midwares.HandleNotFound)
	session.Init(r)
	router.Init(r)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var wg sync.WaitGroup

	// http_server.addr 必须是 host:port（例如 ":8080"）；缺失时不再静默监听 :80，写成 "8080" 时给出明确提示。
	addr := config.Config.GetString("http_server.addr")
	if _, _, err := net.SplitHostPort(addr); addr == "" || err != nil {
		zap.L().Fatal(`Invalid http_server.addr in conf/config.yaml (expected host:port such as ":8080")`, zap.String("addr", addr), zap.Error(err))
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: 2 * time.Second,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			zap.L().Fatal("Server Error Occurred", zap.Error(err))
		}
	}() // 启动 HTTP 服务

	wg.Add(1)
	go func() {
		defer wg.Done()
		circuitBreaker.Probe.Start(ctx)
	}() // 运行熔断探活

	<-ctx.Done()
	zap.L().Info("Shutdown Server...")
	wg.Wait()

	// 关闭服务器（5秒超时时间）
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		zap.L().Error("Server Shutdown Failed", zap.Error(err))
	}

	zap.L().Info("Server Closed")
} // 启动服务并处理优雅关闭
