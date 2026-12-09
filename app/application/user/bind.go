package user

import (
	"context"
	"time"

	"go.uber.org/zap"
)

// 绑定类型，取值与旧版 funnelApi.LoginType 相同。
const (
	LoginTypeZF    = "ZF"
	LoginTypeOauth = "OAUTH"
)

// BindFunnelPassword 与旧版 BindZFPassword / BindOauthPassword 加 SetZFPassword / SetOauthPassword 一致：
// 按熔断器选择地址，用明文密码校验（学年参数沿用旧版 string(rune(年份))），成功后加密并整行写回（忽略写回错误）。
func (s *service) BindFunnelPassword(ctx context.Context, u *User, loginType, password string) error {
	host, err := s.ports.PickFunnelHost(loginType == LoginTypeZF, loginType == LoginTypeOauth)
	if err != nil {
		return err
	}
	if loginType == LoginTypeZF {
		u.ZFPassword = password
	} else {
		u.OauthPassword = password
	}
	if err := s.ports.BindFunnel(u.StudentID, password, string(rune(time.Now().Year())), "3", host, loginType); err != nil {
		zap.L().Error("绑定账号失败", zap.Error(err),
			zap.String("studentID", u.StudentID),
			zap.String("loginType", loginType),
			zap.String("api", host))
		return err
	}
	s.encrypt(u)
	_ = s.repo.SaveAllColumns(ctx, *u)
	return nil
} // 绑定正方或统一认证密码

// SendYxyCode 与旧版 SendVerificationCode 一致：每次生成新设备号，先取安全令牌再发送验证码。
// 两类错误分开返回，因为旧版对令牌错误返回系统异常、对发送错误原样返回。
func (s *service) SendYxyCode(phoneNum string) (error, error) {
	deviceID := s.ports.NewDeviceID()
	token, err := s.ports.YxySecurityToken(deviceID)
	if err != nil {
		return err, nil
	}
	return nil, s.ports.YxySendCode(token, deviceID, phoneNum)
} // 发送易校园验证码

// LoginYxy 与旧版 LoginYxy 一致：登录成功后依次写入设备号、易校园 uid、手机号，
// 每一步都加密并整行写回，再解密供下一步使用（写回错误被忽略）。
func (s *service) LoginYxy(ctx context.Context, u *User, code, phoneNum string) error {
	deviceID := s.ports.NewDeviceID()
	uid, err := s.ports.YxyLoginByCode(code, deviceID, phoneNum)
	if err != nil {
		return err
	}
	save := func(apply func()) {
		apply()
		s.encrypt(u)
		_ = s.repo.SaveAllColumns(ctx, *u)
	} // 修改一个字段后加密并整行写回
	save(func() { u.DeviceID = deviceID }) // 写设备号
	s.decrypt(u)
	save(func() { u.YxyUid = uid }) // 写易校园 uid
	s.decrypt(u)
	save(func() { u.PhoneNum = phoneNum }) // 写手机号
	return nil
} // 绑定易校园账号

// ForgetPassword 与旧版 userServices.DelPassword 一致：仅当 ports.InvalidCredential(err) 为真时，
// 按类型清除正方（ZF）、统一认证（OAUTH）或图书馆（Library）密码，加密后整行写回（忽略写回错误）。
func (s *service) ForgetPassword(ctx context.Context, u *User, err error, passwordType string) {
	if s.ports.InvalidCredential == nil || !s.ports.InvalidCredential(err) {
		return
	}
	switch passwordType {
	case LoginTypeZF:
		u.ZFPassword = ""
	case LoginTypeOauth:
		u.OauthPassword = ""
	case "Library":
		u.LibPassword = ""
	}
	s.encrypt(u)
	_ = s.repo.SaveAllColumns(ctx, *u)
} // 清除失效的密码
