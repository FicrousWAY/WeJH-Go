package logger

import (
	"github.com/sirupsen/logrus"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// nlogCore 是把 zap 日志转写到 mygo nlog（logrus）实例的 zapcore.Core。
// 旧代码继续调用 zap.L()，输出格式、文件与级别由 nlog 配置（config.yaml 的 log 段）决定。
// Fatal 的退出与 Panic 的 panic 仍由 zap 在 Write 之后执行。
type nlogCore struct {
	logger *logrus.Logger
	fields []zapcore.Field
}

func newNlogCore(l *logrus.Logger) zapcore.Core {
	return &nlogCore{logger: l}
} // 创建 nlog 桥接 Core

// NewZapBridge 返回把日志写入给定 nlog（logrus）实例的 zap logger。
func NewZapBridge(l *logrus.Logger) *zap.Logger {
	return zap.New(newNlogCore(l))
} // 构造 zap 到 nlog 的桥接 logger

func (c *nlogCore) Enabled(level zapcore.Level) bool {
	return c.logger.IsLevelEnabled(toLogrusLevel(level))
} // 按 nlog 级别判断是否记录

func (c *nlogCore) With(fields []zapcore.Field) zapcore.Core {
	clone := &nlogCore{logger: c.logger}
	clone.fields = append(append([]zapcore.Field{}, c.fields...), fields...)
	return clone
} // 附加上下文字段

func (c *nlogCore) Check(entry zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if c.Enabled(entry.Level) {
		return ce.AddCore(entry, c)
	}
	return ce
} // 级别允许时登记本 Core

func (c *nlogCore) Write(entry zapcore.Entry, fields []zapcore.Field) error {
	enc := zapcore.NewMapObjectEncoder()
	for _, f := range c.fields {
		f.AddTo(enc)
	}
	for _, f := range fields {
		f.AddTo(enc)
	}
	data := logrus.Fields{}
	for k, v := range enc.Fields {
		data[k] = v
	}
	level := toLogrusLevel(entry.Level)
	e := c.logger.WithTime(entry.Time)
	if level == logrus.PanicLevel {
		// logrus 写完 Panic 级别日志后会自行 panic：在此 recover，真正的 panic（或 DPanic 的不 panic）仍由 zap 决定。
		// Panic 级别始终启用，因此无论 log.level 配置多低，这类日志都不会被丢弃。
		data["zap_level"] = entry.Level.String()
		func() {
			defer func() { _ = recover() }() // 吞掉 logrus 自身的 panic
			e.WithFields(data).Log(logrus.PanicLevel, entry.Message)
		}() // 以 panic 级别写入
		return nil
	}
	e.WithFields(data).Log(level, entry.Message)
	return nil
} // 转写一条日志到 nlog

func (c *nlogCore) Sync() error {
	return nil
} // lumberjack 写入无需额外同步

func toLogrusLevel(l zapcore.Level) logrus.Level {
	switch l {
	case zapcore.DebugLevel:
		return logrus.DebugLevel
	case zapcore.InfoLevel:
		return logrus.InfoLevel
	case zapcore.WarnLevel:
		return logrus.WarnLevel
	case zapcore.ErrorLevel:
		return logrus.ErrorLevel
	case zapcore.DPanicLevel, zapcore.PanicLevel:
		return logrus.PanicLevel
	case zapcore.FatalLevel:
		return logrus.FatalLevel
	}
	return logrus.InfoLevel
} // 映射 zap 级别到 logrus 级别
