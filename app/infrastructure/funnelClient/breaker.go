package funnelClient

import (
	"context"
	"math/rand/v2"
	"slices"
	"sync"
	"time"

	"wejh-go/app/apiException"
)

// 登录方式，取值同时是 funnel 请求中的 type 参数。
const (
	loginOauth = "OAUTH"
	loginZF    = "ZF"
)

// openAfter 是熔断阈值：连续失败超过该次数后摘除地址。
const openAfter = 50

// target 是一个可单独熔断的调用目标：某个 funnel 地址加一种登录方式。
type target struct {
	host, loginType string
}

// breaker 为正方相关请求选择 funnel 地址，并在地址持续失败时摘除、由探活恢复。
// 规则与旧版一致：全部地址启动时都不可用，探活成功后才加入；连续失败超过 50 次摘除；成功一次即清零。
type breaker struct {
	probe func(target) error // 以探活账号请求一次，返回 nil 表示可用

	mu        sync.Mutex
	failures  map[target]int
	available map[string][]string // 登录方式 -> 可用地址
	pending   []target            // 等待探活恢复的目标
}

func newBreaker(hosts []string, probe func(target) error) *breaker {
	b := &breaker{probe: probe, failures: map[target]int{}, available: map[string][]string{}}
	for _, host := range hosts {
		b.pending = append(b.pending, target{host, loginOauth}, target{host, loginZF})
	}
	return b
} // 创建熔断器

// pick 按用户已绑定的登录方式随机选择一个可用地址；两种方式都可用时各约一半。
func (b *breaker) pick(zf, oauth bool) (host, loginType string, err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	zf = zf && len(b.available[loginZF]) > 0
	oauth = oauth && len(b.available[loginOauth]) > 0
	switch {
	case zf && oauth:
		loginType = loginZF
		if rand.IntN(100) > 50 {
			loginType = loginOauth
		}
	case oauth:
		loginType = loginOauth
	case zf:
		loginType = loginZF
	default:
		return "", "", apiException.NoApiAvailable
	}
	hosts := b.available[loginType]
	return hosts[rand.IntN(len(hosts))], loginType, nil
} // 选择地址与登录方式

// report 记录一次调用结果；连续失败超过阈值时摘除该目标并等待探活恢复。
func (b *breaker) report(t target, ok bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if ok {
		b.failures[t] = 0
		return
	}
	b.failures[t]++
	i := slices.Index(b.available[t.loginType], t.host)
	if b.failures[t] > openAfter && i >= 0 {
		b.available[t.loginType] = slices.Delete(b.available[t.loginType], i, i+1)
		b.pending = append(b.pending, t)
	}
} // 记录调用结果

// probePending 并发探活全部等待恢复的目标，成功的重新加入可用地址。
func (b *breaker) probePending() {
	b.mu.Lock()
	targets := slices.Clone(b.pending)
	b.mu.Unlock()
	var wg sync.WaitGroup
	for _, t := range targets {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if b.probe(t) != nil {
				return
			}
			b.mu.Lock()
			defer b.mu.Unlock()
			b.failures[t] = 0
			b.available[t.loginType] = append(b.available[t.loginType], t.host)
			b.pending = slices.DeleteFunc(b.pending, func(p target) bool { return p == t }) // 移出等待列表
		}() // 探活一个目标
	}
	wg.Wait()
} // 执行一轮探活

// run 启动时探活一次，之后按间隔重复，直到 ctx 结束。
func (b *breaker) run(ctx context.Context, interval time.Duration) {
	b.probePending()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			b.probePending()
		case <-ctx.Done():
			return
		}
	}
} // 定时探活
