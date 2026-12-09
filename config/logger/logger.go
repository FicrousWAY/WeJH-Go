package logger

import (
	"github.com/zjutjh/mygo/nlog"
	"go.uber.org/zap"
)

// Init 按 conf/config.yaml 的 log 段（mygo nlog 格式）创建日志实例，
// 并把全局 zap logger 接到该实例上，旧代码的 zap.L() 调用因此统一输出为 nlog 格式（D-010）。
func Init() error {
	if err := nlog.Boot()(); err != nil {
		return err
	}
	zap.ReplaceGlobals(NewZapBridge(nlog.Pick()))
	zap.L().Info("Logger initialized")
	return nil
} // 初始化 nlog 并桥接全局 zap
