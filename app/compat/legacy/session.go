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

// userInfoDTO 复刻旧版 /user/info 与密码登录返回中的 user 对象（gin.H，键按字母序输出）。
func userInfoDTO(u *user.User) gin.H {
	return gin.H{
		"id":        u.ID,
		"username":  u.Username,
		"studentID": u.StudentID,
		"bind": gin.H{
			"zf":    u.ZFPassword != "",
			"yxy":   u.YxyUid != "",
			"oauth": u.OauthPassword != "",
		},
		"userType":        u.Type,
		"phoneNum":        u.PhoneNum,
		"createTime":      u.CreateTime,
		"themePreference": u.ThemePreference,
	}
} // 映射为旧版用户信息

// GetUserInfo 适配 POST /api/user/info。
func GetUserInfo(users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		u, err := currentUser(c, users)
		if err != nil {
			apiException.AbortWithException(c, apiException.NotLogin, err)
			return
		}
		utils.JsonSuccessResponse(c, gin.H{"user": userInfoDTO(u)})
	} // 返回当前用户信息
} // 适配旧版用户信息
