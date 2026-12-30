// Package yxyClient 是易校园服务的客户端，实现 yxy.Client 端口与用户模块需要的易校园登录接口，
// 并缓存电费房间号与用电记录。
package yxyClient

import (
	"context"
	"net/url"
	"sync"

	"wejh-go/app/apiException"
	"wejh-go/app/application/yxy"
	"wejh-go/app/infrastructure/httpclient"

	"github.com/go-redis/redis/v8"
	"github.com/mitchellh/mapstructure"
)

const (
	pathSecurityToken   = "api/v1/login/security-token"
	pathSendCode        = "api/v1/login/send-code"
	pathLoginByCode     = "api/v1/login/code"
	pathSilentLogin     = "api/v1/login/silent"
	pathCardBalance     = "api/v1/card/balance"
	pathCardRecords     = "api/v1/card/consumption-records"
	pathElecBalance     = "api/v1/electricity/surplus"
	pathElecRecharge    = "api/v1/electricity/recharge-records"
	pathElecConsumption = "api/v1/electricity/usage-records"
	pathBusInfo         = "api/v1/bus/info"
	pathBusAnnouncement = "api/v1/bus/announcement"
)

// Client 是易校园客户端。
type Client struct {
	host       string
	cache      *redis.Client
	background sync.WaitGroup // 仍在进行的静默登录
}

var _ yxy.Client = (*Client)(nil)

// New 创建易校园客户端；host 以 / 结尾（biz.yxy.host），cache 用于房间号与用电记录。
func New(host string, cache *redis.Client) *Client {
	return &Client{host: host, cache: cache}
} // 创建易校园客户端

// Wait 等待后台的静默登录结束或 ctx 到期，在服务关停时调用。
func (c *Client) Wait(ctx context.Context) {
	done := make(chan struct{})
	go func() {
		c.background.Wait()
		close(done)
	}() // 等待全部后台请求
	select {
	case <-done:
	case <-ctx.Done():
	}
} // 等待后台请求结束

// response 是易校园的响应信封。
type response struct {
	Code int         `json:"code"`
	Data interface{} `json:"data"`
}

// errorCodes 把一个接口特有的响应码映射为业务错误；0 为成功，未列出的一律为系统异常。
type errorCodes map[int]error

// check 按响应码返回业务错误。
func (r response) check(codes errorCodes) error {
	if r.Code == 0 {
		return nil
	}
	if err, ok := codes[r.Code]; ok {
		return err
	}
	return apiException.ServerError
} // 映射响应码

// get 发送 GET 请求；传输失败或响应无法解析时为 RequestError。
func (c *Client) get(path string, params url.Values) (response, error) {
	var r response
	var session httpclient.Session
	if err := session.Get(c.host+path+"?"+params.Encode(), &r); err != nil {
		return r, apiException.RequestError
	}
	return r, nil
} // GET 请求

// post 发送 JSON 请求；传输失败或响应无法解析时为 RequestError。
func (c *Client) post(path string, body map[string]string) (response, error) {
	var r response
	var session httpclient.Session
	if err := session.PostJSON(c.host+path, body, &r); err != nil {
		return r, apiException.RequestError
	}
	return r, nil
} // POST 请求

// decode 把响应数据解码为 T；数据为 null 时得到零值。
func decode[T any](r response) (T, error) {
	var out T
	err := mapstructure.Decode(r.Data, &out)
	return out, err
} // 解码响应数据

// query 发送 GET 请求、映射响应码并解码数据，是全部查询接口的公共流程。
func query[T any](c *Client, path string, params url.Values, codes errorCodes) (T, error) {
	r, err := c.get(path, params)
	if err == nil {
		err = r.check(codes)
	}
	if err != nil {
		var zero T
		return zero, err
	}
	return decode[T](r)
} // 查询一个接口
