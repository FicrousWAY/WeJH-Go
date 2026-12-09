package user

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

// ErrWrongPassword 表示本地账号密码错误（旧版 apiException.NoThatPasswordOrWrong）。
var ErrWrongPassword = errors.New("wrong password")

// Ports 汇总账户用例用到的外部调用（B-003：当前接到旧版统一用户中心与微信客户端）。
// 统一用户中心返回的错误原样交给适配层（旧版返回 apiException 错误，其中重新激活为 ReactiveErr）。
type Ports struct {
	Login         func(studentID, password string) error
	Register      func(studentID, password, iid, email string) error
	DeleteAccount func(studentID, iid string) error
	ResetPass     func(studentID, iid, password string) error
	// Wechat 用小程序登录 code 换取 openID。
	Wechat func(code string) (string, error)
	// ReactiveErr 是统一用户中心“账号已激活”的错误值，注册时被忽略（旧版按 == 比较）。
	ReactiveErr error

	// PickFunnelHost 按熔断器选择正方/统一认证的可用 funnel 地址（旧版 circuitBreaker.CB.GetApi）。
	PickFunnelHost func(zf, oauth bool) (string, error)
	// BindFunnel 用学号与明文密码在 funnel 校验绑定（旧版 funnelServices.BindPassword）。
	BindFunnel func(studentID, password, year, term, host, loginType string) error
	// NewDeviceID 生成易校园设备号（旧版 utils.GenerateRandomDeviceID）。
	NewDeviceID func() string
	// YxySecurityToken / YxySendCode / YxyLoginByCode 是易校园登录接口（旧版 yxyServices）。
	YxySecurityToken func(deviceID string) (string, error)
	YxySendCode      func(securityToken, deviceID, phoneNum string) error
	YxyLoginByCode   func(code, deviceID, phoneNum string) (uid string, err error)
	// InvalidCredential 判断外部错误是否表示密码失效（旧版：等于 NoThatPasswordOrWrong 或 OAuthNotUpdate）。
	InvalidCredential func(err error) bool
}

// FindByUsername 按用户名取用户并解密；用户名为空时与旧版一样不加条件。不存在时返回 ErrNotFound。
func (s *service) FindByUsername(ctx context.Context, username string) (*User, error) {
	u, err := s.repo.FirstByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	s.decrypt(&u)
	return &u, nil
} // 按用户名取用户

// Authenticate 与旧版 AuthByPassword 的校验分支一致：本科生、研究生经统一用户中心校验，
// 其他类型（管理员等）比较本地 SHA-256 密码哈希。
func (s *service) Authenticate(_ context.Context, u *User, password string) error {
	if u.Type != Postgraduate && u.Type != Undergraduate {
		h := sha256.New()
		h.Write([]byte(password))
		if u.JHPassword != hex.EncodeToString(h.Sum(nil)) {
			return ErrWrongPassword
		}
		return nil
	}
	return s.ports.Login(u.Username, password)
} // 校验登录密码

// WechatOpenID 用小程序 code 换取 openID。
func (s *service) WechatOpenID(code string) (string, error) {
	return s.ports.Wechat(code)
} // 换取 openID

// FindByWechatOpenID 与旧版 GetUserByWechatOpenID 一致：任何错误都视为找不到（返回 nil）；
// openID 为空时不加条件，会取到主键最小的用户。
func (s *service) FindByWechatOpenID(ctx context.Context, openID string) *User {
	u, err := s.repo.FirstByWechatOpenID(ctx, openID)
	if err != nil {
		return nil
	}
	s.decrypt(&u)
	return &u
} // 按 openID 取用户
