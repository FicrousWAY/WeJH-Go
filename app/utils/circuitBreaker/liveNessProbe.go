package circuitBreaker

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
	"wejh-go/app/apiException"
	"wejh-go/app/utils/fetch"

	"wejh-go/config/api/funnelApi"
	cbConfig "wejh-go/config/circuitBreaker"
)

var Probe *LiveNessProbe

// probeAccount 是探活使用的账号（旧版沿用 models.User，只读取这三个字段）。
type probeAccount struct {
	StudentID     string
	ZFPassword    string
	OauthPassword string
}

type LiveNessProbe struct {
	sync.Mutex
	ApiMap   map[string]funnelApi.LoginType
	Duration time.Duration
	User     *probeAccount
}

func NewLiveNessProbe(config cbConfig.LiveNessProbeConfig) *LiveNessProbe {
	user := &probeAccount{
		StudentID:     config.StudentId,
		OauthPassword: config.OauthPassword,
		ZFPassword:    config.ZFPassword,
	}
	return &LiveNessProbe{
		ApiMap:   make(map[string]funnelApi.LoginType),
		Duration: config.Duration,
		User:     user,
	}
} // 创建探活器

func (l *LiveNessProbe) Add(api string, loginType funnelApi.LoginType) {
	l.Lock()
	defer l.Unlock()
	l.ApiMap[api+string(loginType)] = loginType
} // 加入待探活接口

func (l *LiveNessProbe) Remove(key string) {
	l.Lock()
	defer l.Unlock()
	delete(l.ApiMap, key)
} // 移除待探活接口

func (l *LiveNessProbe) probeTogether() {
	l.Lock()
	tasks := make(map[string]funnelApi.LoginType, len(l.ApiMap))
	for k, v := range l.ApiMap {
		tasks[k] = v
	}
	l.Unlock()
	var wg sync.WaitGroup
	for apiKey, loginType := range tasks {
		wg.Add(1)
		go func(apikey string, lt funnelApi.LoginType) {
			defer wg.Done()
			api := strings.TrimSuffix(apikey, string(lt))
			if err := liveNess(l.User, api, lt); err == nil {
				CB.LB.Add(api, lt)
				CB.Success(api, lt)
				l.Remove(apikey)
			}
		}(apiKey, loginType) // 探活单个接口，恢复后重新加入负载均衡
	}
	wg.Wait()
} // 并发探活全部待恢复接口
func (l *LiveNessProbe) Start(ctx context.Context) {
	l.probeTogether()
	ticker := time.NewTicker(l.Duration)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			l.probeTogether()
		case <-ctx.Done():
			return
		}
	}
} // 定时探活直到 context 结束

func liveNess(u *probeAccount, api string, loginType funnelApi.LoginType) error {
	var password string
	if loginType == funnelApi.Oauth {
		password = u.OauthPassword
	} else {
		password = u.ZFPassword
	}
	form := url.Values{}
	form.Add("username", u.StudentID)
	form.Add("password", password)
	form.Add("type", string(loginType))
	form.Add("year", strconv.Itoa(time.Now().Year()-1))
	form.Add("term", "上")

	f := fetch.Fetch{}
	f.Init()

	rc := struct {
		Code int `json:"code" binding:"required"`
	}{}
	for i := 0; i < 5; i++ {
		res, err := f.PostForm(api+string(funnelApi.ZFClassTable), form)
		if err != nil {
			return err
		}
		if err = json.Unmarshal(res, &rc); err != nil {
			return err
		}
		if rc.Code != 413 {
			break
		}
	}
	if rc.Code == 200 || rc.Code == 412 || rc.Code == 416 {
		return nil
	}
	return apiException.ServerError
} // 以探活账号请求课表接口判断地址是否恢复（413 时最多重试 5 次）
