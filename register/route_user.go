package register

import (
	"wejh-go/app/compat/legacy"
	"wejh-go/app/midwares"

	"github.com/gin-gonic/gin"
)

func userRouterInit(r *gin.RouterGroup, deps dependencies) {
	user := r.Group("/user")
	{
		user.POST("/create/student/wechat", legacy.BindOrCreateStudentUserFromWechat(deps.user, deps.theme))
		user.POST("/create/student", legacy.CreateStudentUser(deps.user, deps.theme))

		user.POST("/login/wechat", legacy.WeChatLogin(deps.user))
		user.POST("/login", legacy.AuthByPassword(deps.user))
		user.POST("/login/session", legacy.AuthBySession(deps.user))

		user.POST("/info", midwares.CheckLogin, legacy.GetUserInfo(deps.user))

		user.POST("/del", midwares.CheckLogin, legacy.DelAccount(deps.user))
		user.POST("/repass", midwares.CheckLogin, legacy.ResetPass(deps.user))
		user.POST("/theme", midwares.CheckLogin, legacy.SetThemePreference(deps.themePref, deps.user))

		bind := user.Group("/bind", midwares.CheckLogin)
		{
			bind.POST("/zf", legacy.BindZFPassword(deps.user))
			bind.POST("/yxy/send/code", legacy.SendVerificationCode(deps.user))
			bind.POST("/yxy/login", legacy.LoginYxy(deps.user))
			bind.POST("/oauth", legacy.BindOauthPassword(deps.user))
		}
	}
} // 注册用户路由
