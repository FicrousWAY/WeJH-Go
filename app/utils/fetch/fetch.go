package fetch

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Fetch struct {
	Cookie []*http.Cookie
	client *http.Client
}

func (f *Fetch) InitUnSafe() {
	f.client = &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }, // 不跟随重定向
		Timeout:       time.Second * 15,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}
} // 初始化跳过 TLS 校验的 HTTP 客户端

func (f *Fetch) Init() {
	f.client = &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }, // 不跟随重定向
		Timeout:       time.Second * 15,
	}
} // 初始化 HTTP 客户端
func (f *Fetch) SkipTlsCheck() {
	f.client.Transport = &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
} // 切换为跳过 TLS 校验

func (f *Fetch) Get(url string) ([]byte, error) {
	response, err := f.GetRaw(url)
	if err != nil {
		return nil, err
	}
	s, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	return s, nil
} // GET 请求并读取响应体

func (f *Fetch) GetRaw(url string) (*http.Response, error) {
	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	for _, v := range f.Cookie {
		request.AddCookie(v)
	}
	response, err := f.client.Do(request)
	if err != nil {
		return nil, err
	}
	f.Cookie = cookieMerge(f.Cookie, response.Cookies())
	return response, err
} // GET 请求并返回原始响应

func (f *Fetch) PostFormRaw(url string, requestData url.Values) (*http.Response, error) {
	request, _ := http.NewRequest("POST", url, strings.NewReader(requestData.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, v := range f.Cookie {
		request.AddCookie(v)
	}
	return f.client.Do(request)
} // POST 表单并返回原始响应

func (f *Fetch) PostForm(url string, requestData url.Values) ([]byte, error) {
	response, err := f.PostFormRaw(url, requestData)
	if err != nil {
		return nil, err
	}
	f.Cookie = cookieMerge(f.Cookie, response.Cookies())
	return ioutil.ReadAll(response.Body)
} // POST 表单并读取响应体

func (f *Fetch) PostJsonFormRaw(url string, requestData map[string]any) (*http.Response, error) {
	bytesData, _ := json.Marshal(requestData)
	request, _ := http.NewRequest("POST", url, bytes.NewReader(bytesData))
	request.Header.Set("Content-Type", "application/json")
	for _, v := range f.Cookie {
		request.AddCookie(v)
	}
	return f.client.Do(request)
} // POST JSON 并返回原始响应

func (f *Fetch) PostJsonForm(url string, requestData map[string]any) ([]byte, error) {
	response, err := f.PostJsonFormRaw(url, requestData)
	if err != nil {
		return nil, err
	}
	f.Cookie = cookieMerge(f.Cookie, response.Cookies())
	return ioutil.ReadAll(response.Body)
} // POST JSON 并读取响应体

func cookieMerge(cookieA []*http.Cookie, cookieB []*http.Cookie) []*http.Cookie {

	for _, v := range cookieB {
		for k, v2 := range cookieA {
			if v.Name == v2.Name {
				cookieA = append(cookieA[:k], cookieA[k+1:]...)
				break
			}
		}
	}
	cookieA = append(cookieA, cookieB...)
	return cookieA
} // 合并 Cookie，同名时以后者为准
