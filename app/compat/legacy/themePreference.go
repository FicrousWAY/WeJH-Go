package legacy

import (
	"wejh-go/app/apiException"
	"wejh-go/app/application/themepreference"
	"wejh-go/app/application/user"
	"wejh-go/app/utils"

	"github.com/gin-gonic/gin"
)

// themePreferenceForm 与旧版 userController.ThemeRequest 一致（含 oneof 校验）。
type themePreferenceForm struct {
	Theme string `json:"theme" binding:"required,oneof=light dark auto"`
}

// SetThemePreference 适配 POST /api/user/theme；与旧版一致，先检查登录，再校验请求体。
func SetThemePreference(svc themepreference.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := currentUser(c, users)
		if err != nil {
			apiException.AbortWithException(c, apiException.NotLogin, err)
			return
		}
		var req themePreferenceForm
		if err := c.ShouldBindJSON(&req); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		if err := svc.Set(c, int64(uint(user.ID)), req.Theme); err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, gin.H{"themePreference": req.Theme})
	} // 保存当前用户的主题偏好
} // 适配旧版设置主题偏好
