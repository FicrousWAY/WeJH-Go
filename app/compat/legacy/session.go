package legacy

import (
	"wejh-go/app/application/user"

	"github.com/gin-gonic/gin"
)

// GetUserInfo 适配 POST /api/user/info。
//
//	@Summary		当前用户信息
//	@Description	返回当前登录用户的信息与绑定状态。
//	@Tags			user
//	@Produce		json
//	@Success		200	{object}	Envelope{data=userData}
//	@x-error-codes	[200404,200503]
//	@x-auth			"login"
//	@x-init-state	"initialized"
//	@Router			/user/info [post]
func GetUserInfo(users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		u := loginUser(c, users)
		if u == nil {
			return
		}
		success(c, userData{User: userInfoDTO(u)})
	} // 返回当前用户信息
} // 适配旧版用户信息
