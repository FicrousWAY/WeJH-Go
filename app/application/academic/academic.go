// Package academic 定义正方教务（课表、成绩、考试、空教室）与图书馆查询的新应用 API。
// 外部调用（funnel）与凭证失效判断经端口注入；旧版 HTTP 协议由 app/compat/legacy 适配。
package academic

import (
	"context"
	"encoding/json"
	"time"

	"wejh-go/app/application/user"

	"go.uber.org/zap"
)

// 正方查询种类与对应的失败日志（与旧版 zfController 一致）。
const (
	ClassTable   = "classtable"
	Score        = "score"
	MidTermScore = "midtermscore"
	Exam         = "exam"
)

var failMessages = map[string]string{
	ClassTable:   "获取课表失败",
	Score:        "获取期末分数失败",
	MidTermScore: "获取期中分数失败",
	Exam:         "获取考试信息失败",
}

// Credentials 是调用 funnel 所需的学号与明文密码。
type Credentials struct {
	StudentID     string
	ZFPassword    string
	OauthPassword string
}

// RoomQuery 是空教室查询条件。
type RoomQuery struct {
	Year, Term, Campus, Weekday, Sections, Week string
}

// Funnel 是 funnel 服务端口（旧版 funnelServices 与熔断器，含其重试与熔断计数）。
type Funnel interface {
	// PickHost 按可用密码选择 funnel 地址与登录方式（旧版 circuitBreaker.CB.GetApi）。
	PickHost(zf, oauth bool) (host, loginType string, err error)
	Term(kind string, c Credentials, year, term, host, loginType string) (interface{}, error)
	Room(c Credentials, q RoomQuery, host, loginType string) (interface{}, error)
	LibraryCurrent(c Credentials) (interface{}, error)
	LibraryHistory(c Credentials) (interface{}, error)
}

// Cache 是空教室结果的 Redis 缓存端口（使用请求 context）。
type Cache interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key, value string, ttl time.Duration) error
}

// Users 是凭证失效时清除密码所需的用户服务端口。
type Users interface {
	// ForgetPassword 在 invalid(err) 为真时清除对应密码并整行写回（旧版 userServices.DelPassword）。
	ForgetPassword(ctx context.Context, u *user.User, err error, passwordType string)
}

// Service 是正方与图书馆查询的新应用 API。
type Service interface {
	Term(ctx context.Context, u *user.User, kind, year, term string) (interface{}, error)
	// Room 先查 Redis 缓存（命中但无法解析时返回 ErrCacheCorrupt），未命中时查询 funnel 并缓存 1 小时。
	Room(ctx context.Context, u *user.User, q RoomQuery) (interface{}, error)
	LibraryCurrent(ctx context.Context, u *user.User) (interface{}, error)
	LibraryHistory(ctx context.Context, u *user.User) (interface{}, error)
}

// CacheError 表示缓存结果无法解析或写入失败（旧版返回系统异常）。
type CacheError struct{ Err error }

func (e CacheError) Error() string { return e.Err.Error() } // 返回原始错误信息

func (e CacheError) Unwrap() error { return e.Err } // 暴露原始错误

// service 是正方与图书馆查询的实现。
type service struct {
	funnel Funnel
	cache  Cache
	users  Users
}

// NewService 创建正方与图书馆查询服务。
func NewService(funnel Funnel, cache Cache, users Users) Service {
	return &service{funnel: funnel, cache: cache, users: users}
} // 创建查询服务

func credentials(u *user.User) Credentials {
	return Credentials{StudentID: u.StudentID, ZFPassword: u.ZFPassword, OauthPassword: u.OauthPassword}
} // 取用户凭证

// fail 与旧版一致：记录失败日志，按需清除失效密码后返回原错误。
func (s *service) fail(ctx context.Context, u *user.User, msg string, err error, loginType, host string) error {
	zap.L().Error(msg, zap.Error(err),
		zap.String("studentID", u.StudentID),
		zap.String("loginType", loginType),
		zap.String("api", host))
	s.users.ForgetPassword(ctx, u, err, loginType)
	return err
} // 处理查询失败

func (s *service) Term(ctx context.Context, u *user.User, kind, year, term string) (interface{}, error) {
	host, loginType, err := s.funnel.PickHost(u.ZFPassword != "", u.OauthPassword != "")
	if err != nil {
		return nil, err
	}
	result, err := s.funnel.Term(kind, credentials(u), year, term, host, loginType)
	if err != nil {
		return nil, s.fail(ctx, u, failMessages[kind], err, loginType, host)
	}
	return result, nil
} // 学期类查询

func (s *service) Room(ctx context.Context, u *user.User, q RoomQuery) (interface{}, error) {
	host, loginType, err := s.funnel.PickHost(u.ZFPassword != "", u.OauthPassword != "")
	if err != nil {
		return nil, err
	}
	cacheKey := "room:" + q.Year + ":" + q.Term + ":" + q.Campus + ":" + q.Weekday + ":" + q.Week + ":" + q.Sections
	if cached, cacheErr := s.cache.Get(ctx, cacheKey); cacheErr == nil {
		var result []map[string]interface{}
		if err := json.Unmarshal([]byte(cached), &result); err != nil {
			return nil, CacheError{err}
		}
		return result, nil
	}
	result, err := s.funnel.Room(credentials(u), q, host, loginType)
	if err != nil {
		return nil, s.fail(ctx, u, "获取空教室失败", err, loginType, host)
	}
	if result != nil {
		raw, _ := json.Marshal(result)
		if err := s.cache.Set(ctx, cacheKey, string(raw), time.Hour); err != nil {
			return nil, CacheError{err}
		}
	}
	return result, nil
} // 空教室查询（带缓存）

func (s *service) LibraryCurrent(ctx context.Context, u *user.User) (interface{}, error) {
	list, err := s.funnel.LibraryCurrent(credentials(u))
	if err != nil {
		s.users.ForgetPassword(ctx, u, err, "Library")
		return nil, err
	}
	return list, nil
} // 当前借阅

func (s *service) LibraryHistory(ctx context.Context, u *user.User) (interface{}, error) {
	list, err := s.funnel.LibraryHistory(credentials(u))
	if err != nil {
		s.users.ForgetPassword(ctx, u, err, "Library")
		return nil, err
	}
	return list, nil
} // 历史借阅
