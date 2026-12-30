package register

import (
	"wejh-go/app/compat/legacy"

	"github.com/gin-gonic/gin"
)

// Route 注册全部旧版路由（gbc-template 的 register.Route 约定）：/api 前缀下按初始化状态分为两组。
func Route(r *gin.Engine, res Resources) {
	const pre = "/api"
	deps := newDependencies(res)
	docsRouterInit(r) // 非生产环境的 Swagger 文档（辅助路径，不受初始化状态守卫）

	api := r.Group(pre, legacy.RequireInit(deps.sysconfig))
	{
		systemRouterInit(api, deps)
		userRouterInit(api, deps)
		funcRouterInit(api, deps)
		adminRouterInit(api, deps)
	}
	init := r.Group(pre, legacy.RequireUninit(deps.sysconfig))
	{
		initRouterInit(init, deps)
	}
} // 注册全部旧版路由
