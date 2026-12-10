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
//
//	@Summary		密码登录
//	@Description	本科生、研究生由统一用户中心校验密码，其他类型比较本地 SHA-256 哈希。成功后设置 session Cookie（Path=/api，7 天）。
//	@Tags			user
//	@Accept			json
//	@Produce		json
//	@Param			body	body		passwordLoginForm	true	"用户名与密码"
//	@Success		200		{object}	Envelope{data=userData}
//	@x-error-codes	[200404,200500,200501,200503,200504,200506]
//	@x-init-state	"initialized"
//	@Router			/user/login [post]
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
		utils.JsonSuccessResponse(c, userData{User: userInfoDTO(u)})
	} // 校验密码并登录
} // 适配旧版密码登录

// AuthBySession 适配 POST /api/user/login/session；与旧版一致，会话无效时返回系统异常而非未登录，返回体不含 oauth 绑定。
//
//	@Summary		会话登录（续期）
//	@Description	用已有的 session Cookie 重新写入会话（续期 7 天）并返回用户。会话无效时返回 200500 而不是未登录（旧版行为）；返回的绑定状态不含 oauth。
//	@Tags			user
//	@Produce		json
//	@Success		200	{object}	Envelope{data=sessionUserData}
//	@x-error-codes	[200404,200500]
//	@x-init-state	"initialized"
//	@Router			/user/login/session [post]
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
		utils.JsonSuccessResponse(c, sessionUserData{User: sessionUserView{
			Bind:            sessionBindStatusDTO{Yxy: u.YxyUid != "", Zf: u.ZFPassword != ""},
			CreateTime:      u.CreateTime,
			ID:              u.ID,
			PhoneNum:        u.PhoneNum,
			StudentID:       u.StudentID,
			ThemePreference: u.ThemePreference,
			UserType:        u.Type,
			Username:        u.Username,
		}})
	} // 续期会话并返回用户
} // 适配旧版会话登录

// WeChatLogin 适配 POST /api/user/login/wechat；与旧版一致，返回体不含 themePreference。
//
//	@Summary		微信小程序登录
//	@Description	用小程序 wx.login 的 code 换取 openID，找到已绑定的用户后设置 session Cookie。换取失败返回 200500；返回体不含 themePreference。
//	@Tags			user
//	@Accept			json
//	@Produce		json
//	@Param			body	body		wechatLoginForm	true	"小程序登录 code"
//	@Success		200		{object}	Envelope{data=wechatUserData}
//	@x-error-codes	[200404,200500,200501,200503]
//	@x-init-state	"initialized"
//	@Router			/user/login/wechat [post]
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
		utils.JsonSuccessResponse(c, wechatUserData{User: wechatUserView{
			Bind:       bindStatusDTO{Oauth: u.OauthPassword != "", Yxy: u.YxyUid != "", Zf: u.ZFPassword != ""},
			CreateTime: u.CreateTime,
			ID:         u.ID,
			PhoneNum:   u.PhoneNum,
			StudentID:  u.StudentID,
			UserType:   u.Type,
			Username:   u.Username,
		}})
	} // 换取 openID 并登录
} // 适配旧版微信登录
