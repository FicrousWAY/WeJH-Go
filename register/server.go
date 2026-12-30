package register

import (
	"context"
	"errors"
	"net/http"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"wejh-go/app/compat/legacy"
	"wejh-go/config/session"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"
	"github.com/zjutjh/mygo/foundation/crontab"
	"go.uber.org/zap"
)

// Server 是兼容的 HTTP 服务启动器，作为默认运行器与 server 子命令使用。
// 不使用 mygo httpserver.StartHTTPServer：它会增加 X-Request-ID 响应头、改变 panic 响应体、
// 默认 10 秒关停且没有 ReadHeaderTimeout（见 doc/refactor/plan-gbc-skeleton.md 第 2 节）。
// 中间件顺序、地址校验、2 秒读头超时、熔断探活与 5 秒优雅关停与旧版 main.go 一致。
func Server(_ *cobra.Command, _ []string) error {
	r := gin.Default()
	r.Use(cors.Default())
	r.Use(legacy.ErrHandler())
	r.NoMethod(legacy.HandleNotFound)
	r.NoRoute(legacy.HandleNotFound)
	session.Init(r, resources.Redis)
	Route(r, resources)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	srv := &http.Server{
		Addr:              listenAddr(),
		Handler:           r,
		ReadHeaderTimeout: 2 * time.Second,
	}
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			zap.L().Fatal("Server Error Occurred", zap.Error(err))
		}
	}() // 启动 HTTP 服务

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		resources.Funnel.RunProbe(ctx)
	}() // 运行熔断探活

	if hasCompanionJobs() {
		go crontab.Run(CronWithHTTPServer) // 伴生定时任务（gbc-template 约定），仅在登记了任务时启动
	}

	<-ctx.Done()
	zap.L().Info("Shutdown Server...")
	wg.Wait()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		zap.L().Error("Server Shutdown Failed", zap.Error(err))
	}
	resources.Yxy.Wait(shutdownCtx)

	zap.L().Info("Server Closed")
	return nil
} // 启动兼容 HTTP 服务并处理优雅关闭
