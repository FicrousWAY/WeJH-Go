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
