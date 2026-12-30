package user

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"go.uber.org/zap"
)

// ErrUserExists 表示用户名已注册（旧版 apiException.UserAlreadyExisted）。
var ErrUserExists = errors.New("user already exists")

// ErrOpenIDBound 表示 openID 已绑定其他账号（旧版 apiException.OpenIDError）。
var ErrOpenIDBound = errors.New("openid already bound")

// RegisterCommand 是学生注册的输入；WechatOpenID 非 nil 时为小程序注册。
type RegisterCommand struct {
	Username     string
	Password     string
	StudentID    string
	IDCardNumber string
	Email        string
	Type         uint
	WechatOpenID *string
}

// hashPassword 返回旧版使用的 SHA-256 十六进制哈希。
func hashPassword(password string) string {
	sum := sha256.Sum256([]byte(password))
	return hex.EncodeToString(sum[:])
} // 计算密码哈希

// RegisterStudent 与旧版 CreateStudentUser / CreateStudentUserWechat 一致。
func (s *service) RegisterStudent(ctx context.Context, cmd RegisterCommand) (*User, error) {
	if cmd.WechatOpenID != nil && s.FindByWechatOpenID(ctx, *cmd.WechatOpenID) != nil {
		return nil, ErrOpenIDBound
	}
	u, err := s.createStudent(ctx, cmd)
	if cmd.WechatOpenID == nil || err != nil {
		return u, err
	}
	u.WechatOpenID = *cmd.WechatOpenID
	_ = s.repo.SaveAllColumns(ctx, *u) // 旧版忽略该 Save 的错误
	return u, nil
} // 注册学生账号

// createStudent 与旧版 CreateStudentUser 一致：插入失败时仍返回已构造的用户与错误。
func (s *service) createStudent(ctx context.Context, cmd RegisterCommand) (*User, error) {
	if existing, _ := s.FindByUsername(ctx, cmd.Username); existing != nil {
		return nil, ErrUserExists
	}
	if err := s.ports.Register(cmd.StudentID, cmd.Password, cmd.IDCardNumber, cmd.Email); err != nil && err != s.ports.ReactiveErr {
		return nil, err
	}
	u := &User{JHPassword: hashPassword(cmd.Password), Username: cmd.Username, Type: int(cmd.Type), StudentID: cmd.StudentID, CreateTime: time.Now()}
	s.encrypt(ctx, u)
	err := s.repo.Insert(ctx, u)
	return u, err
} // 创建学生账号

// DeleteAccount 先注销统一用户中心账号，再按主键删除本地用户（会话不清除，与旧版一致）。
func (s *service) DeleteAccount(ctx context.Context, u *User, iid string) error {
	if err := s.ports.DeleteAccount(u.Username, iid); err != nil {
		return err
	}
	return s.repo.DeleteByID(ctx, u.ID)
} // 注销账号

// ResetPassword 先在统一用户中心重置，再以新哈希为盐重新加密敏感字段并写回非零值字段。
func (s *service) ResetPassword(ctx context.Context, u *User, iid, password string) error {
	if err := s.ports.ResetPass(u.Username, iid, password); err != nil {
		return err
	}
	u.JHPassword = hashPassword(password)
	s.encrypt(ctx, u)
	return s.repo.UpdateNonZero(ctx, *u)
} // 重置密码

// CreateAdmin 与旧版 userServices.CreateAdmin 一致：不校验输入、不读取密钥，学号即用户名。
func (s *service) CreateAdmin(ctx context.Context, username, password string, adminType int) error {
	return s.repo.Insert(ctx, &User{JHPassword: hashPassword(password), Username: username, Type: adminType, StudentID: username, CreateTime: time.Now()})
} // 创建管理账号

// BindStatus 与旧版 adminServices.GetBindStatus 一致：按学号精确查询，不解密，只看密文是否为空。
func (s *service) BindStatus(ctx context.Context, studentID string) (bool, bool, error) {
	u, err := s.repo.FirstByStudentIDExact(ctx, studentID)
	if err != nil {
		return false, false, err
	}
	return u.ZFPassword != "", u.OauthPassword != "", nil
} // 查询绑定状态

// SetThemePreference 保存主题偏好并记录结果（日志内容与旧版相同）。
func (s *service) SetThemePreference(ctx context.Context, id int, theme string) error {
	if err := s.repo.UpdateThemePreference(ctx, id, theme); err != nil {
		zap.L().Error("更新用户主题偏好数据库失败", zap.Int("userID", id), zap.Error(err))
		return err
	}
	zap.L().Info("更新用户主题偏好成功", zap.Int("userID", id), zap.String("theme", theme))
	return nil
} // 保存主题偏好

// ExistingStudentIDs 返回给定学号中实际存在的学号。
func (s *service) ExistingStudentIDs(ctx context.Context, studentIDs []string) ([]string, error) {
	return s.repo.ExistingStudentIDs(ctx, studentIDs)
} // 查询存在的学号
