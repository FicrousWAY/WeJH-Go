package legacy

import (
	"errors"

	"wejh-go/app/apiException"
	"wejh-go/app/application/user"
	"wejh-go/app/utils"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// currentUser 与旧版 sessionServices.GetUserSession 一致：Cookie 会话中没有 id 时报错；
// 有 id 但查不到用户时清除会话中的 id 再报错。id 按 int 断言（旧版写入的是 int）。
func currentUser(c *gin.Context, users user.Service) (*user.User, error) {
	webSession := sessions.Default(c)
	id := webSession.Get("id")
	if id == nil {
		return nil, errors.New("")
	}
	u, _ := users.GetByID(c, id.(int))
	if u == nil {
		clearSession(c)
		return nil, errors.New("")
	}
	return u, nil
} // 由 Cookie 会话取当前用户

// clearSession 与旧版 sessionServices.ClearUserSession 一致（忽略保存错误）。
func clearSession(c *gin.Context) {
	webSession := sessions.Default(c)
	webSession.Delete("id")
	_ = webSession.Save()
} // 清除会话中的用户 id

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
		u, err := currentUser(c, users)
		if err != nil {
			apiException.AbortWithException(c, apiException.NotLogin, err)
			return
		}
		utils.JsonSuccessResponse(c, userData{User: userInfoDTO(u)})
	} // 返回当前用户信息
} // 适配旧版用户信息
