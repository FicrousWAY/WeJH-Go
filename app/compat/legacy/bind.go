package legacy

import (
	"wejh-go/app/apiException"
	"wejh-go/app/application/user"
	"wejh-go/app/utils"

	"github.com/gin-gonic/gin"
)

// 以下请求体与旧版 userController/bind.go 中的定义逐字段一致（均无 binding 规则）。
type bindPasswordForm struct {
	PassWord string `json:"password"`
}
type yxyPhoneForm struct {
	PhoneNum string `json:"phoneNum"`
}
type yxyLoginForm struct {
	PhoneNum string `json:"phoneNum"`
	Code     string `json:"code"`
}

// bindFunnel 是正方与统一认证绑定共用的适配逻辑：先解码请求体，再检查登录。
func bindFunnel(c *gin.Context, users user.Service, loginType string) {
	var postForm bindPasswordForm
	if err := c.ShouldBindJSON(&postForm); err != nil {
		apiException.AbortWithException(c, apiException.ParamError, err)
		return
	}
	u, err := currentUser(c, users)
	if err != nil {
		apiException.AbortWithException(c, apiException.NotLogin, err)
		return
	}
	if err := users.BindFunnelPassword(c, u, loginType, postForm.PassWord); err != nil {
		apiException.AbortWithError(c, err)
		return
	}
	utils.JsonSuccessResponse(c, nil)
} // 绑定 funnel 密码

// BindZFPassword 适配 POST /api/user/bind/zf。
//
//	@Summary		绑定正方密码
//	@Description	用熔断器选出的 funnel 地址以该密码查询一次课表来校验，成功后保存密码。没有可用地址时返回 200527；funnel 请求失败或响应无法解析时返回 200500。成功时 data 为 null。
//	@Tags			user
//	@Accept			json
//	@Produce		json
//	@Param			body	body		bindPasswordForm	true	"密码"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200503,200504,200526,200527]
//	@x-auth			"login"
//	@x-init-state	"initialized"
//	@Router			/user/bind/zf [post]
func BindZFPassword(users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		bindFunnel(c, users, user.LoginTypeZF)
	} // 绑定正方密码
} // 适配旧版绑定正方密码

// BindOauthPassword 适配 POST /api/user/bind/oauth。
//
//	@Summary		绑定统一身份认证密码
//	@Description	校验方式同绑定正方密码，使用统一身份认证登录。成功时 data 为 null。
//	@Tags			user
//	@Accept			json
//	@Produce		json
//	@Param			body	body		bindPasswordForm	true	"密码"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200503,200504,200526,200527]
//	@x-auth			"login"
//	@x-init-state	"initialized"
//	@Router			/user/bind/oauth [post]
func BindOauthPassword(users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		bindFunnel(c, users, user.LoginTypeOauth)
	} // 绑定统一认证密码
} // 适配旧版绑定统一认证密码

// SendVerificationCode 适配 POST /api/user/bind/yxy/send/code；令牌错误为系统异常，发送错误原样返回。
//
//	@Summary		发送易校园验证码
//	@Description	每次生成新的设备号，取易校园安全令牌后向该手机号发送验证码。成功时 data 为 null。
//	@Tags			user
//	@Accept			json
//	@Produce		json
//	@Param			body	body		yxyPhoneForm	true	"手机号"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200503,200506,200507,200517,200524]
//	@x-auth			"login"
//	@x-init-state	"initialized"
//	@Router			/user/bind/yxy/send/code [post]
func SendVerificationCode(users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm yxyPhoneForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		if _, err := currentUser(c, users); err != nil {
			apiException.AbortWithException(c, apiException.NotLogin, err)
			return
		}
		tokenErr, sendErr := users.SendYxyCode(postForm.PhoneNum)
		if tokenErr != nil {
			apiException.AbortWithException(c, apiException.ServerError, tokenErr)
			return
		}
		if sendErr != nil {
			apiException.AbortWithError(c, sendErr)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 发送易校园验证码
} // 适配旧版发送易校园验证码

// LoginYxy 适配 POST /api/user/bind/yxy/login。
//
//	@Summary		易校园验证码登录（绑定）
//	@Description	用验证码登录易校园，保存新设备号、易校园 uid 与手机号。成功时 data 为 null。
//	@Tags			user
//	@Accept			json
//	@Produce		json
//	@Param			body	body		yxyLoginForm	true	"手机号与验证码"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200503,200506,200509,200517,200528]
//	@x-auth			"login"
//	@x-init-state	"initialized"
//	@Router			/user/bind/yxy/login [post]
func LoginYxy(users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm yxyLoginForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		u, err := currentUser(c, users)
		if err != nil {
			apiException.AbortWithException(c, apiException.NotLogin, err)
			return
		}
		if err := users.LoginYxy(c, u, postForm.Code, postForm.PhoneNum); err != nil {
			apiException.AbortWithError(c, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 绑定易校园账号
} // 适配旧版易校园登录
