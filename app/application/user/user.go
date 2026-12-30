// Package user 定义用户账户用例的新应用 API、业务规则与仓储端口。
// 旧版 HTTP 协议（含 Cookie 会话）由 app/compat/legacy 适配。
package user

import (
	"context"
	"errors"
	"time"

	"wejh-go/app/utils"
)

// ErrNotFound 表示用户不存在（对应 GORM 的 ErrRecordNotFound）。
var ErrNotFound = errors.New("record not found")

// 用户类型，取值与旧版 models.UserType 相同。
const (
	Undergraduate        = 0
	Postgraduate         = 1
	ForU                 = 2
	Admin                = 3
	StudentAffairsCenter = 4
)

// User 是已解密敏感字段的用户，与持久化模型及旧版 JSON DTO 解耦。
type User struct {
	ID              int
	Username        string
	Type            int
	StudentID       string
	JHPassword      string
	WechatOpenID    string
	UnionID         string
	LibPassword     string
	ZFPassword      string
	DeviceID        string
	PhoneNum        string
	YxyUid          string
	OauthPassword   string
	CreateTime      time.Time // NULL 读作零值时间，与旧版非指针模型一致
	ThemePreference string
}

// Repository 是用户服务依赖的仓储端口，返回数据库中的原始（加密）字段。
type Repository interface {
	// FirstByID 按主键取用户；id 为 0 时与旧版结构体条件一样不加条件。不存在时返回 ErrNotFound。
	FirstByID(ctx context.Context, id int) (User, error)
	// FirstByUsername / FirstByWechatOpenID 按字段取主键最小的用户；参数为空时不加条件。
	FirstByUsername(ctx context.Context, username string) (User, error)
	FirstByWechatOpenID(ctx context.Context, openID string) (User, error)
	// FirstByStudentIDExact 对应 Where("student_id = ?", sid).First：空学号也作为条件。
	FirstByStudentIDExact(ctx context.Context, studentID string) (User, error)
	// Insert 插入用户并回填主键（主题偏好为空时由数据库默认值 auto 填充）。
	Insert(ctx context.Context, u *User) error
	// SaveAllColumns 对应旧版结构体 Save：按主键更新全部非主键列（含零值）；没有行被修改时改为 upsert。
	SaveAllColumns(ctx context.Context, u User) error
	// UpdateNonZero 对应 Model(User{}).Where(User{Username, ID}).Updates(user)：条件与写入都跳过零值字段。
	UpdateNonZero(ctx context.Context, u User) error
	DeleteByID(ctx context.Context, id int) error
	// UpdateThemePreference 只更新主题偏好一列，不存在的用户不报错。
	UpdateThemePreference(ctx context.Context, id int, theme string) error
	// ClearYxyDevice 清空易校园设备号；clearUID 为真时同时清空易校园 uid。
	ClearYxyDevice(ctx context.Context, id int, clearUID bool) error
	// ExistingStudentIDs 返回存在的学号（不排序，可能重复）。
	ExistingStudentIDs(ctx context.Context, studentIDs []string) ([]string, error)
}

// KeyProvider 返回敏感字段的加密密钥；同一请求内由入口预取，不会重复访问 Redis。
type KeyProvider func(ctx context.Context) string

// Service 是用户账户的新应用 API。
type Service interface {
	// GetByID 按主键取用户并解密敏感字段；出错时返回 nil。
	GetByID(ctx context.Context, id int) (*User, error)
	FindByUsername(ctx context.Context, username string) (*User, error)
	Authenticate(ctx context.Context, u *User, password string) error
	WechatOpenID(code string) (string, error)
	FindByWechatOpenID(ctx context.Context, openID string) *User
	RegisterStudent(ctx context.Context, cmd RegisterCommand) (*User, error)
	DeleteAccount(ctx context.Context, u *User, iid string) error
	ResetPassword(ctx context.Context, u *User, iid, password string) error
	CreateAdmin(ctx context.Context, username, password string, adminType int) error
	BindStatus(ctx context.Context, studentID string) (zf, oauth bool, err error)
	BindFunnelPassword(ctx context.Context, u *User, loginType, password string) error
	SendYxyCode(phoneNum string) (tokenErr, sendErr error)
	LoginYxy(ctx context.Context, u *User, code, phoneNum string) error
	ForgetPassword(ctx context.Context, u *User, err error, passwordType string)
	// SetThemePreference 保存主题偏好（取值由适配层按旧版规则校验）。
	SetThemePreference(ctx context.Context, id int, theme string) error
	// UnbindYxy 解除易校园绑定：清空设备号，clearUID 为真时同时清空 uid。
	UnbindYxy(ctx context.Context, id int, clearUID bool) error
	// ExistingStudentIDs 返回给定学号中实际存在的学号。
	ExistingStudentIDs(ctx context.Context, studentIDs []string) ([]string, error)
}

// service 是用户 API 的实现。
type service struct {
	repo  Repository
	key   KeyProvider
	ports Ports
}

// NewService 创建用户服务。
func NewService(repo Repository, key KeyProvider, ports Ports) Service {
	return &service{repo: repo, key: key, ports: ports}
} // 创建用户服务

func (s *service) GetByID(ctx context.Context, id int) (*User, error) {
	u, err := s.repo.FirstByID(ctx, id)
	if err != nil {
		return nil, err
	}
	s.decrypt(ctx, &u)
	return &u, nil
} // 按主键取用户并解密

// decrypt 与旧版 userServices.DecryptUserKeyInfo 一致：总是先读取密钥（可能回写 Redis 缓存），
// 再去掉以 JHPassword 为盐的后缀；密文异常时同样会越界 panic。
func (s *service) decrypt(ctx context.Context, u *User) {
	key := s.key(ctx)
	strip := func(field *string) {
		if *field != "" {
			slt := utils.AesDecrypt(*field, key)
			*field = slt[0 : len(slt)-len(u.JHPassword)]
		}
	} // 解密一个字段并去掉盐
	strip(&u.ZFPassword)
	strip(&u.LibPassword)
	strip(&u.PhoneNum)
	strip(&u.OauthPassword)
} // 解密敏感字段

// encrypt 与旧版 EncryptUserKeyInfo 一致：总是先读取密钥，再以 JHPassword 为盐加密非空的敏感字段。
func (s *service) encrypt(ctx context.Context, u *User) {
	key := s.key(ctx)
	seal := func(field *string) {
		if *field != "" {
			*field = utils.AesEncrypt(*field+u.JHPassword, key)
		}
	} // 加盐加密一个字段
	seal(&u.ZFPassword)
	seal(&u.LibPassword)
	seal(&u.PhoneNum)
	seal(&u.OauthPassword)
} // 加密敏感字段
