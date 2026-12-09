package funnelApi

import "wejh-go/config/config"

// FunnelHost 是funnel服务地址；由 Load 在启动时读取一次（与旧版包级初始化一样，运行中修改配置不会生效）。
var FunnelHost string

// Load 读取funnel服务地址，必须在配置加载之后、处理请求之前调用。
func Load() {
	FunnelHost = config.Config.GetString("biz.funnel.host")
} // 读取funnel服务地址

type FunnelApi string

const (
	ZFClassTable   FunnelApi = "student/zf/table"
	ZFScore        FunnelApi = "student/zf/score"
	ZFMidTermScore FunnelApi = "student/zf/midtermscore"
	ZFExam         FunnelApi = "student/zf/exam"
	ZFRoom         FunnelApi = "student/zf/room"
	LibraryCurrent FunnelApi = "student/library/borrow/current"
	LibraryHistory FunnelApi = "student/library/borrow/history"
)
