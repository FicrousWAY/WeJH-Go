package register

import (
	_ "wejh-go/doc/swagger" // 注册生成的 Swagger 规范（swag.ReadDoc）

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/zjutjh/mygo/config"
)

// docsPath 是 Swagger UI 与规范的挂载路径：位于 /api 下，与会话 Cookie 的 Path=/api 同源，
// 浏览器中可以先调用登录接口再试其他需要登录的接口。
const docsPath = "/api/swagger"

// docsEnabled 只在 app.env 明确配置为 dev 或 test 时开放文档（D-050）。
// 不使用 config.AppEnv()：它把未配置或未知的值当作 dev，会让漏配环境的生产实例暴露文档。
// 配置尚未加载时（如只构建路由的 routedump 工具）config.Pick 会 panic，此时同样不开放。
func docsEnabled() (enabled bool) {
	defer func() {
		if recover() != nil {
			enabled = false
		}
	}() // 配置未加载时按不开放处理
	return docsEnabledFor(config.Pick().GetString("app.env"))
} // 判断是否开放 Swagger 文档

// docsEnabledFor 按 app.env 的原始值判断：只有 dev 与 test（区分大小写）开放。
func docsEnabledFor(env string) bool {
	return env == config.AppEnvDev || env == config.AppEnvTest
} // 按环境值判断是否开放文档

// docsRouterInit 在非生产环境挂载 Swagger UI（GET /api/swagger/index.html）与规范（GET /api/swagger/doc.json）。
// 这些辅助路径直接挂在引擎上，不经过业务路由的初始化状态守卫，也不属于旧版业务路由。
func docsRouterInit(r *gin.Engine) {
	mountDocs(r, docsEnabled())
} // 注册 Swagger 文档路由

// mountDocs 在 enabled 为真时挂载文档路由。
func mountDocs(r *gin.Engine, enabled bool) {
	if !enabled {
		return
	}
	r.GET(docsPath+"/*any", ginSwagger.WrapHandler(swaggerFiles.Handler,
		ginSwagger.URL(docsPath+"/doc.json"),
		ginSwagger.PersistAuthorization(true)))
} // 挂载 Swagger 文档路由
