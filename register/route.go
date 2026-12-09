package register

import (
	"wejh-go/app/midwares"

	"github.com/gin-gonic/gin"
)

// Route 注册全部旧版路由（gbc-template 的 register.Route 约定）：/api 前缀下按初始化状态分为两组。
func Route(r *gin.Engine) {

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
		initRouterInit(init, deps)
	}
} // 注册全部旧版路由
