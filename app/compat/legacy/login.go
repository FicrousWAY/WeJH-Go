package legacy

import (
	"errors"

	"wejh-go/app/apiException"
	"wejh-go/app/application/user"
	"wejh-go/app/utils"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// 以下请求体与旧版 userController/auth.go 中的定义逐字段一致。
type passwordLoginForm struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}
type wechatLoginForm struct {
	Code string `json:"code" binding:"required"`
}

// setSession 与旧版 sessionServices.SetUserSession 一致：7 天、Path=/api，会话 id 以 int 写入。
func setSession(c *gin.Context, u *user.User) error {
	webSession := sessions.Default(c)
	webSession.Options(sessions.Options{MaxAge: 3600 * 24 * 7, Path: "/api"})
	webSession.Set("id", u.ID)
	return webSession.Save()
} // 写入登录会话

// AuthByPassword 适配 POST /api/user/login。
func AuthByPassword(users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm passwordLoginForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		u, err := users.FindByUsername(c, postForm.Username)
		if errors.Is(err, user.ErrNotFound) {
			apiException.AbortWithException(c, apiException.UserNotFind, err)
			return
		}
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		if err := users.Authenticate(c, u, postForm.Password); err != nil {
			if errors.Is(err, user.ErrWrongPassword) {
				err = apiException.NoThatPasswordOrWrong
			}
			apiException.AbortWithError(c, err) // 统一用户中心的 apiException 错误原样返回
			return
		}
		if err := setSession(c, u); err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, gin.H{"user": userInfoDTO(u)})
	} // 校验密码并登录
} // 适配旧版密码登录

// AuthBySession 适配 POST /api/user/login/session；与旧版一致，会话无效时返回系统异常而非未登录，返回体不含 oauth 绑定。
func AuthBySession(users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		u, err := currentUser(c, users)
		if err == nil {
			err = setSession(c, u)
		}
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, gin.H{"user": gin.H{
			"id":        u.ID,
			"username":  u.Username,
			"studentID": u.StudentID,
			"bind": gin.H{
				"zf":  u.ZFPassword != "",
				"yxy": u.YxyUid != "",
			},
			"userType":        u.Type,
			"phoneNum":        u.PhoneNum,
			"createTime":      u.CreateTime,
			"themePreference": u.ThemePreference,
		}})
	} // 续期会话并返回用户
} // 适配旧版会话登录

// WeChatLogin 适配 POST /api/user/login/wechat；与旧版一致，返回体不含 themePreference。
func WeChatLogin(users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm wechatLoginForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		openID, err := users.WechatOpenID(postForm.Code)
		if err != nil {
			apiException.AbortWithException(c, apiException.OpenIDError, err)
			return
		}
		u := users.FindByWechatOpenID(c, openID)
		if u == nil {
			apiException.AbortWithException(c, apiException.UserNotFind, nil)
			return
		}
		if err := setSession(c, u); err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, gin.H{"user": gin.H{
			"id":        u.ID,
			"username":  u.Username,
			"studentID": u.StudentID,
			"bind": gin.H{
				"zf":    u.ZFPassword != "",
				"yxy":   u.YxyUid != "",
				"oauth": u.OauthPassword != "",
			},
			"userType":   u.Type,
			"phoneNum":   u.PhoneNum,
			"createTime": u.CreateTime,
		}})
	} // 换取 openID 并登录
} // 适配旧版微信登录
