package legacy

import (
	"errors"
	"strings"

	"wejh-go/app/apiException"
	"wejh-go/app/application/theme"
	"wejh-go/app/application/user"
	"wejh-go/app/utils"

	"github.com/gin-gonic/gin"
)

// 以下请求体与旧版 userController、adminController 中的定义逐字段一致（含 binding 规则）。
type createStudentUserForm struct {
	Username     string `json:"username"  binding:"required"`
	Password     string `json:"password"  binding:"required"`
	StudentID    string `json:"studentID"  binding:"required"`
	IDCardNumber string `json:"idCardNumber"  binding:"required"`
	Email        string `json:"email"  binding:"required"`
	Type         uint   `json:"type"  `
}
type createStudentUserWechatForm struct {
	Username     string `json:"username"  binding:"required"`
	Password     string `json:"password"  binding:"required"`
	StudentID    string `json:"studentID"  binding:"required"`
	IDCardNumber string `json:"idCardNumber"  binding:"required"`
	Email        string `json:"email"  binding:"required"`
	Code         string `json:"code"  binding:"required"`
	Type         uint   `json:"type" `
}
type accountIdentityForm struct {
	IDCard    string `json:"iid" binding:"required"`
	StudentID string `json:"stuid" binding:"required"`
}
type rePassForm struct {
	IDCard    string `json:"iid" binding:"required"`
	StudentID string `json:"stuid" binding:"required"`
	Password  string `json:"password" binding:"required"`
}
type adminAccountForm struct {
	UserName  string `json:"username"`
	Password  string `json:"password"`
	AdminType int    `json:"admintype"`
}
type bindStatusQuery struct {
	StudentID string `form:"student_id"`
}

// accountError 把账户用例的错误映射回旧版：本包错误转为对应 apiException，其余（含统一用户中心错误）原样交给 AbortWithError。
func accountError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, user.ErrUserExists):
		err = apiException.UserAlreadyExisted
	case errors.Is(err, user.ErrOpenIDBound):
		err = apiException.OpenIDError
	}
	apiException.AbortWithError(c, err)
} // 映射账户错误

// finishRegistration 与旧版注册后续步骤一致：创建默认主题权限，再写入登录会话。
func finishRegistration(c *gin.Context, themes theme.Service, u *user.User, studentID string) {
	if err := themes.EnsureDefault(c, studentID); err != nil {
		apiException.AbortWithException(c, apiException.ServerError, err)
		return
	}
	if err := setSession(c, u); err != nil {
		apiException.AbortWithException(c, apiException.ServerError, err)
		return
	}
	utils.JsonSuccessResponse(c, nil)
} // 完成注册

// CreateStudentUser 适配 POST /api/user/create/student；学号、用户名、身份证号先转大写。
//
//	@Summary		注册学生账号
//	@Description	学号、用户名、身份证号先转为大写；在统一用户中心注册（通行证已存在时视为成功），本地创建用户与默认主题权限后设置 session Cookie。成功时 data 为 null。
//	@Tags			user
//	@Accept			json
//	@Produce		json
//	@Param			body	body		createStudentUserForm	true	"注册信息"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200506,200508,200510,200511]
//	@x-init-state	"initialized"
//	@Router			/user/create/student [post]
func CreateStudentUser(users user.Service, themes theme.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm createStudentUserForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		postForm.StudentID = strings.ToUpper(postForm.StudentID)
		postForm.Username = strings.ToUpper(postForm.Username)
		postForm.IDCardNumber = strings.ToUpper(postForm.IDCardNumber)
		u, err := users.RegisterStudent(c, user.RegisterCommand{Username: postForm.Username, Password: postForm.Password,
			StudentID: postForm.StudentID, IDCardNumber: postForm.IDCardNumber, Email: postForm.Email, Type: postForm.Type})
		if err != nil {
			accountError(c, err)
			return
		}
		finishRegistration(c, themes, u, postForm.StudentID)
	} // 注册学生账号
} // 适配旧版学生注册

// BindOrCreateStudentUserFromWechat 适配 POST /api/user/create/student/wechat；先换取 openID，再转大写并注册。
//
//	@Summary		小程序注册学生账号
//	@Description	先用 code 换取 openID（失败或该 openID 已绑定用户时返回 200500），其余同注册学生账号，并把 openID 写入新用户。成功时 data 为 null。
//	@Tags			user
//	@Accept			json
//	@Produce		json
//	@Param			body	body		createStudentUserWechatForm	true	"注册信息"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200506,200508,200510,200511]
//	@x-init-state	"initialized"
//	@Router			/user/create/student/wechat [post]
func BindOrCreateStudentUserFromWechat(users user.Service, themes theme.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm createStudentUserWechatForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		openID, err := users.WechatOpenID(postForm.Code)
		if err != nil {
			apiException.AbortWithException(c, apiException.OpenIDError, err)
			return
		}
		postForm.StudentID = strings.ToUpper(postForm.StudentID)
		postForm.Username = strings.ToUpper(postForm.Username)
		postForm.IDCardNumber = strings.ToUpper(postForm.IDCardNumber)
		u, err := users.RegisterStudent(c, user.RegisterCommand{Username: postForm.Username, Password: postForm.Password,
			StudentID: postForm.StudentID, IDCardNumber: postForm.IDCardNumber, Email: postForm.Email, Type: postForm.Type, WechatOpenID: &openID})
		if err != nil {
			accountError(c, err)
			return
		}
		finishRegistration(c, themes, u, postForm.StudentID)
	} // 小程序注册学生账号
} // 适配旧版小程序注册

// checkAccountOwner 是注销与改密共用的前置步骤：校验登录，且请求学号必须等于当前用户名。
func checkAccountOwner(c *gin.Context, users user.Service, studentID string) *user.User {
	u, err := currentUser(c, users)
	if err != nil {
		apiException.AbortWithException(c, apiException.NotLogin, err)
		return nil
	}
	if u.Username != studentID {
		apiException.AbortWithException(c, apiException.StudentIdError, nil)
		return nil
	}
	return u
} // 校验账号归属

// DelAccount 适配 POST /api/user/del。
//
//	@Summary		注销账号
//	@Description	stuid 必须等于当前用户名（否则 200513）；先在统一用户中心注销，再删除本地用户。成功时 data 为 null。
//	@Tags			user
//	@Accept			json
//	@Produce		json
//	@Param			body	body		accountIdentityForm	true	"学号与身份证号"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200503,200506,200510,200513]
//	@x-auth			"login"
//	@x-init-state	"initialized"
//	@Router			/user/del [post]
func DelAccount(users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm accountIdentityForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		u := checkAccountOwner(c, users, postForm.StudentID)
		if u == nil {
			return
		}
		if err := users.DeleteAccount(c, u, postForm.IDCard); err != nil {
			apiException.AbortWithError(c, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 注销当前账号
} // 适配旧版注销账号

// ResetPass 适配 POST /api/user/repass。
//
//	@Summary		重置密码
//	@Description	stuid 必须等于当前用户名（否则 200513）；先在统一用户中心重置，再更新本地密码。成功时 data 为 null。
//	@Tags			user
//	@Accept			json
//	@Produce		json
//	@Param			body	body		rePassForm	true	"学号、身份证号与新密码"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200503,200506,200510,200511,200513,200529]
//	@x-auth			"login"
//	@x-init-state	"initialized"
//	@Router			/user/repass [post]
func ResetPass(users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm rePassForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		u := checkAccountOwner(c, users, postForm.StudentID)
		if u == nil {
			return
		}
		if err := users.ResetPassword(c, u, postForm.IDCard, postForm.Password); err != nil {
			apiException.AbortWithError(c, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 重置当前账号密码
} // 适配旧版重置密码

// CreateAdminAccount 适配 POST /api/admin/user/create；与旧版一致，请求体字段不校验。
//
//	@Summary		创建管理账号
//	@Description	与旧版一致，请求体字段不校验。成功时 data 为 null。
//	@Tags			admin
//	@Accept			json
//	@Produce		json
//	@Param			body	body		adminAccountForm	true	"账号"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200502,200503]
//	@x-auth			"admin"
//	@x-init-state	"initialized"
//	@Router			/admin/user/create [post]
func CreateAdminAccount(users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm adminAccountForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		if err := users.CreateAdmin(c, postForm.UserName, postForm.Password, postForm.AdminType); err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 创建管理账号
} // 适配旧版创建管理账号

// GetUserBindStatus 适配 GET /api/admin/user/status?student_id=。
//
//	@Summary		查询学生绑定状态
//	@Description	返回该学号是否已绑定正方与统一认证密码。student_id 不校验（缺失时按空学号查询）。
//	@Tags			admin
//	@Produce		json
//	@Param			student_id	query		string	false	"学号"
//	@Success		200		{object}	Envelope{data=adminBindStatusDTO}
//	@x-error-codes	[200404,200500,200502,200503]
//	@x-auth			"admin"
//	@x-init-state	"initialized"
//	@Router			/admin/user/status [get]
func GetUserBindStatus(users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data bindStatusQuery
		if err := c.ShouldBindQuery(&data); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		zf, oauth, err := users.BindStatus(c, data.StudentID)
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, gin.H{"zf_status": zf, "oauth_status": oauth})
	} // 查询学号绑定状态
} // 适配旧版查询绑定状态

// CheckAdmin 适配 GET /api/admin/check。
//
//	@Summary		检查管理员权限
//	@Description	管理员返回成功（data 为 null）。
//	@Tags			admin
//	@Produce		json
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200502,200503]
//	@x-auth			"admin"
//	@x-init-state	"initialized"
//	@Router			/admin/check [get]
func CheckAdmin(users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		u, err := currentUser(c, users)
		if err != nil {
			apiException.AbortWithException(c, apiException.NotLogin, err)
			return
		}
		if u.Type != user.Admin {
			apiException.AbortWithException(c, apiException.NotAdmin, nil)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 校验当前用户是管理员
} // 适配旧版管理员检查
