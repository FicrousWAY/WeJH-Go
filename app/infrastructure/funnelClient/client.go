// Package funnelClient 是 funnel 服务（正方教务与图书馆）的客户端，含重试、熔断与探活。
package funnelClient

import (
	"context"
	"net/url"
	"strconv"
	"time"

	"wejh-go/app/apiException"
	"wejh-go/app/application/academic"
	"wejh-go/app/infrastructure/httpclient"

	"github.com/go-redis/redis/v8"
)

const (
	pathClassTable     = "student/zf/table"
	pathScore          = "student/zf/score"
	pathMidTermScore   = "student/zf/midtermscore"
	pathExam           = "student/zf/exam"
	pathRoom           = "student/zf/room"
	pathLibraryCurrent = "student/library/borrow/current"
	pathLibraryHistory = "student/library/borrow/history"
)

// termPaths 是各学期类查询的接口路径。
var termPaths = map[string]string{
	academic.ClassTable:   pathClassTable,
	academic.Score:        pathScore,
	academic.MidTermScore: pathMidTermScore,
	academic.Exam:         pathExam,
}

// Config 是 funnel 客户端的配置，启动时读取一次。
type Config struct {
	LibraryHost   string               // 图书馆查询使用的地址（biz.funnel.host）
	ZFHosts       []string             // 正方查询可用的地址（biz.zf_circuit.apis）
	Probe         academic.Credentials // 探活账号
	ProbeInterval time.Duration        // 探活间隔
}

// Client 是 academic.Funnel 的实现。
type Client struct {
	conf    Config
	breaker *breaker
}

var _ academic.Funnel = (*Client)(nil)

// New 创建 funnel 客户端；RunProbe 开始运行后正方查询才有可用地址。
func New(conf Config) *Client {
	c := &Client{conf: conf}
	c.breaker = newBreaker(conf.ZFHosts, c.probe)
	return c
} // 创建 funnel 客户端

// RunProbe 立即探活一次并按间隔重复，直到 ctx 结束。
func (c *Client) RunProbe(ctx context.Context) {
	c.breaker.run(ctx, c.conf.ProbeInterval)
} // 运行探活

// PickHost 按已绑定的密码选择可用的正方地址与登录方式。
func (c *Client) PickHost(zf, oauth bool) (host, loginType string, err error) {
	return c.breaker.pick(zf, oauth)
} // 选择 funnel 地址

// Term 查询课表、成绩、期中成绩或考试。
func (c *Client) Term(kind string, cred academic.Credentials, year, term, host, loginType string) (interface{}, error) {
	return c.zf(host, termPaths[kind], termForm(cred, year, term, loginType), loginType)
} // 学期类查询

// Room 查询空教室。
func (c *Client) Room(cred academic.Credentials, q academic.RoomQuery, host, loginType string) (interface{}, error) {
	form := termForm(cred, q.Year, q.Term, loginType)
	form.Set("campus", q.Campus)
	form.Set("weekday", q.Weekday)
	form.Set("week", q.Week)
	form.Set("sections", q.Sections)
	return c.zf(host, pathRoom, form, loginType)
} // 空教室查询

// VerifyPassword 以课表查询校验正方或统一认证密码。
func (c *Client) VerifyPassword(cred academic.Credentials, year, term, host, loginType string) error {
	_, err := c.Term(academic.ClassTable, cred, year, term, host, loginType)
	return err
} // 校验密码

// LibraryCurrent 查询图书馆当前借阅。
func (c *Client) LibraryCurrent(cred academic.Credentials) (interface{}, error) {
	return c.library(pathLibraryCurrent, cred)
} // 当前借阅

// LibraryHistory 查询图书馆历史借阅。
func (c *Client) LibraryHistory(cred academic.Credentials) (interface{}, error) {
	return c.library(pathLibraryHistory, cred)
} // 历史借阅

// library 查询图书馆；没有统一认证密码时直接返回密码错误，不计入熔断。
func (c *Client) library(path string, cred academic.Credentials) (interface{}, error) {
	if cred.OauthPassword == "" {
		return nil, apiException.NoThatPasswordOrWrong
	}
	r, err := post(c.conf.LibraryHost+path, url.Values{"username": {cred.StudentID}, "password": {cred.OauthPassword}})
	if err != nil {
		return nil, apiException.ServerError
	}
	return r.result()
} // 图书馆查询

// zf 查询正方并把结果计入熔断统计。
func (c *Client) zf(host, path string, form url.Values, loginType string) (interface{}, error) {
	r, err := post(host+path, form)
	c.breaker.report(target{host, loginType}, err == nil && r.healthy())
	if err != nil {
		return nil, apiException.ServerError
	}
	return r.result()
} // 正方查询

// probe 以探活账号请求课表接口，返回 nil 表示该地址可用。
func (c *Client) probe(t target) error {
	r, err := post(t.host+pathClassTable, termForm(c.conf.Probe, strconv.Itoa(time.Now().Year()-1), "上", t.loginType))
	if err != nil {
		return err
	}
	if !r.healthy() {
		return apiException.ServerError
	}
	return nil
} // 探活一个地址

// termForm 构造学期类查询的公共表单，密码按登录方式选择。
func termForm(cred academic.Credentials, year, term, loginType string) url.Values {
	password := cred.ZFPassword
	if loginType == loginOauth {
		password = cred.OauthPassword
	}
	return url.Values{"username": {cred.StudentID}, "password": {password}, "type": {loginType}, "year": {year}, "term": {term}}
} // 构造查询表单

// response 是 funnel 的响应信封。
type response struct {
	Code int         `json:"code"`
	Data interface{} `json:"data"`
}

// healthy 判断响应是否说明服务可用：成功、密码错误与统一认证密码未更新都算可用。
func (r response) healthy() bool {
	return r.Code == 200 || r.Code == 412 || r.Code == 416
} // 是否视为服务可用

// result 把响应码映射为数据或业务错误。
func (r response) result() (interface{}, error) {
	switch r.Code {
	case 200:
		return r.Data, nil
	case 412:
		return nil, apiException.NoThatPasswordOrWrong
	case 416:
		return nil, apiException.OAuthNotUpdate
	}
	return nil, apiException.ServerError
} // 映射 funnel 响应

// post 向 funnel 发送表单；返回 413（验证码识别失败）时重试，最多 5 次。
func post(url string, form url.Values) (response, error) {
	var session httpclient.Session
	var r response
	for i := 0; i < 5; i++ {
		if err := session.PostForm(url, form, &r); err != nil {
			return r, err
		}
		if r.Code != 413 {
			break
		}
	}
	return r, nil
} // 请求 funnel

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
