package legacy

import (
	"time"

	"wejh-go/app/application/user"
)

// 以下 DTO 复刻旧版用户相关接口中 gin.H 的输出：字段按 JSON 键的字母序声明，输出与旧版 map 逐字节一致。

// bindStatusDTO 是完整的绑定状态（正方、统一认证、易校园）。
type bindStatusDTO struct {
	Oauth bool `json:"oauth"` // 是否已绑定统一身份认证密码
	Yxy   bool `json:"yxy"`   // 是否已绑定易校园
	Zf    bool `json:"zf"`    // 是否已绑定正方密码
}

// sessionBindStatusDTO 是会话登录返回的绑定状态；与旧版一致，不含 oauth。
type sessionBindStatusDTO struct {
	Yxy bool `json:"yxy"` // 是否已绑定易校园
	Zf  bool `json:"zf"`  // 是否已绑定正方密码
}

// userInfoView 是密码登录与 /user/info 返回的用户对象。
type userInfoView struct {
	Bind            bindStatusDTO `json:"bind"`            // 绑定状态
	CreateTime      time.Time     `json:"createTime"`      // 注册时间
	ID              int           `json:"id"`              // 用户 id
	PhoneNum        string        `json:"phoneNum"`        // 易校园绑定的手机号
	StudentID       string        `json:"studentID"`       // 学号
	ThemePreference string        `json:"themePreference"` // 主题偏好（light、dark、auto，未设置为空）
	UserType        int           `json:"userType"`        // 用户类型：0 本科生、1 研究生、2 ForU、3 超级管理员、4 学生事务中心
	Username        string        `json:"username"`        // 用户名
}

// sessionUserView 是会话登录返回的用户对象（绑定状态不含 oauth）。
type sessionUserView struct {
	Bind            sessionBindStatusDTO `json:"bind"`            // 绑定状态
	CreateTime      time.Time            `json:"createTime"`      // 注册时间
	ID              int                  `json:"id"`              // 用户 id
	PhoneNum        string               `json:"phoneNum"`        // 易校园绑定的手机号
	StudentID       string               `json:"studentID"`       // 学号
	ThemePreference string               `json:"themePreference"` // 主题偏好
	UserType        int                  `json:"userType"`        // 用户类型
	Username        string               `json:"username"`        // 用户名
}

// wechatUserView 是微信登录返回的用户对象（不含 themePreference）。
type wechatUserView struct {
	Bind       bindStatusDTO `json:"bind"`       // 绑定状态
	CreateTime time.Time     `json:"createTime"` // 注册时间
	ID         int           `json:"id"`         // 用户 id
	PhoneNum   string        `json:"phoneNum"`   // 易校园绑定的手机号
	StudentID  string        `json:"studentID"`  // 学号
	UserType   int           `json:"userType"`   // 用户类型
	Username   string        `json:"username"`   // 用户名
}

// userData、sessionUserData、wechatUserData 是 data 外层的 {"user": ...}。
type userData struct {
	User userInfoView `json:"user"` // 当前用户
}
type sessionUserData struct {
	User sessionUserView `json:"user"` // 当前用户
}
type wechatUserData struct {
	User wechatUserView `json:"user"` // 当前用户
}

// themePreferenceData 是设置主题偏好的返回。
type themePreferenceData struct {
	ThemePreference string `json:"themePreference"` // 刚保存的主题
}

// userInfoDTO 映射为旧版 /user/info 与密码登录返回中的 user 对象。
func userInfoDTO(u *user.User) userInfoView {
	return userInfoView{
		Bind:            bindStatusDTO{Oauth: u.OauthPassword != "", Yxy: u.YxyUid != "", Zf: u.ZFPassword != ""},
		CreateTime:      u.CreateTime,
		ID:              u.ID,
		PhoneNum:        u.PhoneNum,
		StudentID:       u.StudentID,
		ThemePreference: u.ThemePreference,
		UserType:        u.Type,
		Username:        u.Username,
	}
} // 映射为旧版用户信息
