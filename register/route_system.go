package register

import (
	"wejh-go/app/compat/legacy"

	"github.com/gin-gonic/gin"
)

// 注册杂项路由
func systemRouterInit(r *gin.RouterGroup, deps dependencies) {
	r.POST("/announcement", legacy.GetAnnouncement(deps.announcement))
	r.POST("/applist", legacy.GetAppList(deps.applist))
	r.POST("/info", legacy.Info(deps.sysconfig))
} // 注册系统公共路由
