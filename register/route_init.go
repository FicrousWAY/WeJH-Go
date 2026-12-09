package register

import (
	"wejh-go/app/compat/legacy"

	"github.com/gin-gonic/gin"
)

func initRouterInit(r *gin.RouterGroup, deps dependencies) {
	r.GET("/init", legacy.SetInit(deps.sysconfig))
	r.POST("/encrypt", legacy.SetEncryptKey(deps.sysconfig))
	r.POST("/systeminfo", legacy.SetSystemInfo(deps.sysconfig))
} // 注册初始化路由
