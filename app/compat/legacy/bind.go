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
func BindZFPassword(users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		bindFunnel(c, users, user.LoginTypeZF)
	} // 绑定正方密码
} // 适配旧版绑定正方密码

// BindOauthPassword 适配 POST /api/user/bind/oauth。
func BindOauthPassword(users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		bindFunnel(c, users, user.LoginTypeOauth)
	} // 绑定统一认证密码
} // 适配旧版绑定统一认证密码

// SendVerificationCode 适配 POST /api/user/bind/yxy/send/code；令牌错误为系统异常，发送错误原样返回。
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
