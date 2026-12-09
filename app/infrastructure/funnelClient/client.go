// Package funnelClient 把旧版 funnelServices（funnel HTTP 客户端，含重试与熔断计数）适配为 academic.Funnel 端口。
package funnelClient

import (
	"context"
	"time"

	"wejh-go/app/application/academic"
	"wejh-go/app/models"
	"wejh-go/app/services/funnelServices"
	"wejh-go/app/utils/circuitBreaker"
	"wejh-go/config/api/funnelApi"

	"github.com/go-redis/redis/v8"
)

// Client 是 academic.Funnel 的实现。
type Client struct{}

var _ academic.Funnel = Client{}

// legacyUser 构造旧版客户端只读取的三个字段。
func legacyUser(c academic.Credentials) *models.User {
	return &models.User{StudentID: c.StudentID, ZFPassword: c.ZFPassword, OauthPassword: c.OauthPassword}
} // 构造旧版用户参数

// PickHost 调用熔断器选择地址与登录方式。
func (Client) PickHost(zf, oauth bool) (string, string, error) {
	host, loginType, err := circuitBreaker.CB.GetApi(zf, oauth)
	return host, string(loginType), err
} // 选择 funnel 地址

// Term 调用对应的学期类接口。
func (Client) Term(kind string, c academic.Credentials, year, term, host, loginType string) (interface{}, error) {
	u, lt := legacyUser(c), funnelApi.LoginType(loginType)
	switch kind {
	case academic.ClassTable:
		return funnelServices.GetClassTable(u, year, term, host, lt)
	case academic.Score:
		return funnelServices.GetScore(u, year, term, host, lt)
	case academic.MidTermScore:
		return funnelServices.GetMidTermScore(u, year, term, host, lt)
	}
	return funnelServices.GetExam(u, year, term, host, lt)
} // 学期类查询

// Room 调用空教室接口。
func (Client) Room(c academic.Credentials, q academic.RoomQuery, host, loginType string) (interface{}, error) {
	return funnelServices.GetRoom(legacyUser(c), q.Year, q.Term, q.Campus, q.Weekday, q.Week, q.Sections, host, funnelApi.LoginType(loginType))
} // 空教室查询

// LibraryCurrent 调用当前借阅接口。
func (Client) LibraryCurrent(c academic.Credentials) (interface{}, error) {
	return funnelServices.GetCurrentBorrow(legacyUser(c))
} // 当前借阅

// LibraryHistory 调用历史借阅接口。
func (Client) LibraryHistory(c academic.Credentials) (interface{}, error) {
	return funnelServices.GetHistoryBorrow(legacyUser(c))
} // 历史借阅

// RoomCache 是 academic.Cache 的 Redis 实现。
type RoomCache struct {
	Client *redis.Client
}

var _ academic.Cache = RoomCache{}

// Get 读取缓存。
func (r RoomCache) Get(ctx context.Context, key string) (string, error) {
	return r.Client.Get(ctx, key).Result()
} // 读取缓存

// Set 写入带过期时间的缓存。
func (r RoomCache) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	return r.Client.Set(ctx, key, value, ttl).Err()
} // 写入缓存
