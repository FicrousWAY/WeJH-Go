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
//
//	@Summary		设置主题偏好
//	@Description	theme 取 light、dark、auto 之一。返回刚保存的主题。
//	@Tags			user
//	@Accept			json
//	@Produce		json
//	@Param			body	body		themePreferenceForm	true	"主题"
//	@Success		200		{object}	Envelope{data=themePreferenceData}
//	@x-error-codes	[200404,200500,200501,200503]
//	@x-auth			"login"
//	@x-init-state	"initialized"
//	@Router			/user/theme [post]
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
		utils.JsonSuccessResponse(c, themePreferenceData{ThemePreference: req.Theme})
	} // 保存当前用户的主题偏好
} // 适配旧版设置主题偏好
