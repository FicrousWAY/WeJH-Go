package router

import (
	"wejh-go/app/midwares"

	"github.com/gin-gonic/gin"
)

func Init(r *gin.Engine) {

	const pre = "/api"
	deps := newDependencies()

	api := r.Group(pre, midwares.CheckInit)
	{
		systemRouterInit(api, deps)
		userRouterInit(api, deps)
		funcRouterInit(api, deps)
		adminRouterInit(api, deps)
	}
	init := r.Group(pre, midwares.CheckUninit)
	{
		initRouterInit(init)
	}
} // 注册全部旧版路由
