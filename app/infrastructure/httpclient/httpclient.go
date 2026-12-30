// Package httpclient 是访问 funnel、统一用户中心、易校园与微信共用的 HTTP 客户端。
package httpclient

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"go.uber.org/zap"
)

// client 由全部外部服务共用。与旧版一致：超时 15 秒、不跟随重定向、按环境变量使用代理。
// 标准库默认每个主机只保留 2 条空闲连接，并发稍高就要反复建立 TCP/TLS 连接，因此放宽到 100。
var client = &http.Client{
	Timeout:       15 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }, // 不跟随重定向
	Transport:     newTransport(),
}

func newTransport() *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.MaxIdleConns = 300
	t.MaxIdleConnsPerHost = 100
	return t
} // 创建共用连接池

// Session 是一组连续请求；对方在前一次响应中设置的 Cookie 会带到下一次（旧版在重试 funnel 时即如此）。零值可直接使用。
type Session struct {
	cookies []*http.Cookie
}

// Get 发送 GET 请求，并把 JSON 响应解析到 out。
func (s *Session) Get(url string, out any) error {
	return s.do(http.MethodGet, url, "", nil, out)
} // GET 请求

// PostForm 以表单编码发送 POST 请求，并把 JSON 响应解析到 out。
func (s *Session) PostForm(url string, form url.Values, out any) error {
	return s.do(http.MethodPost, url, "application/x-www-form-urlencoded", strings.NewReader(form.Encode()), out)
} // POST 表单

// PostJSON 以 JSON 发送 POST 请求，并把 JSON 响应解析到 out。
func (s *Session) PostJSON(url string, body, out any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	return s.do(http.MethodPost, url, "application/json", bytes.NewReader(raw), out)
} // 以 JSON 发送 POST 请求

// do 发送请求并解析响应；失败时记录日志。查询参数可能含账号信息，日志只记录主机与路径。
func (s *Session) do(method, rawURL, contentType string, body io.Reader, out any) error {
	req, err := http.NewRequest(method, rawURL, body)
	if err != nil {
		return err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if err := s.exchange(req, out); err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err // url.Error 的文案含完整地址
		}
		zap.L().Warn("External request failed", zap.String("host", req.URL.Host), zap.String("path", req.URL.Path), zap.Error(err))
		return err
	}
	return nil
} // 发送请求并解析响应

// exchange 完成一次收发：带上并更新 Cookie，读完响应体（读完并关闭后连接才能复用）再解析。
func (s *Session) exchange(req *http.Request, out any) error {
	for _, c := range s.cookies {
		req.AddCookie(c)
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	for _, c := range resp.Cookies() {
		s.cookies = slices.DeleteFunc(s.cookies, func(old *http.Cookie) bool { return old.Name == c.Name }) // 同名时以新值为准
		s.cookies = append(s.cookies, c)
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
} // 完成一次收发
