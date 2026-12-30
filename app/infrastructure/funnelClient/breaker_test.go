package funnelClient

import (
	"errors"
	"sync"
	"testing"

	"wejh-go/app/apiException"
)

// TestBreakerLifecycle 校验完整过程：启动时没有可用地址，探活成功后可选，连续失败超过 50 次摘除，再次探活后恢复。
func TestBreakerLifecycle(t *testing.T) {
	up := map[target]bool{{"h1", loginZF}: true}
	b := newBreaker([]string{"h1"}, func(tg target) error {
		if up[tg] {
			return nil
		}
		return errors.New("down")
	}) // 按预设决定探活结果
	if _, _, err := b.pick(true, true); err != apiException.NoApiAvailable {
		t.Fatalf("before the first probe: %v", err)
	}
	b.probePending()
	for i := 0; i < 20; i++ { // 统一认证不可用时总是选择正方
		if host, login, err := b.pick(true, true); host != "h1" || login != loginZF || err != nil {
			t.Fatalf("got %s %s %v", host, login, err)
		}
	}
	if _, _, err := b.pick(false, true); err != apiException.NoApiAvailable {
		t.Fatalf("oauth only: %v", err)
	}

	zf := target{"h1", loginZF}
	for i := 0; i < openAfter; i++ {
		b.report(zf, false)
	}
	b.report(zf, true) // 成功一次即清零
	for i := 0; i < openAfter; i++ {
		b.report(zf, false)
	}
	if _, _, err := b.pick(true, false); err != nil {
		t.Fatalf("opened after only %d consecutive failures", openAfter)
	}
	b.report(zf, false)
	b.report(zf, false) // 已摘除后的失败不重复登记探活
	if _, _, err := b.pick(true, false); err != apiException.NoApiAvailable || len(b.pending) != 2 {
		t.Fatalf("not opened: %v pending %v", err, b.pending)
	}
	b.probePending()
	if _, _, err := b.pick(true, false); err != nil || len(b.available[loginZF]) != 1 {
		t.Fatalf("not restored: %v %v", err, b.available)
	}
} // 熔断与恢复

// TestBreakerBalancesLoginTypes 校验两种登录方式都可用时约各占一半，且并发使用安全（配合 -race）。
func TestBreakerBalancesLoginTypes(t *testing.T) {
	b := newBreaker([]string{"h1", "h2"}, func(target) error { return nil }) // 全部可用
	b.probePending()
	var mu sync.Mutex
	counts := map[string]int{}
	var wg sync.WaitGroup
	for w := 0; w < 8; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 1000; i++ {
				host, login, _ := b.pick(true, true)
				b.report(target{host, login}, i%2 == 0)
				mu.Lock()
				counts[host+login]++
				mu.Unlock()
			}
		}() // 并发选择与上报
	}
	wg.Wait()
	if len(counts) != 4 {
		t.Fatalf("not all targets used: %v", counts)
	}
	for k, n := range counts {
		if n < 1600 || n > 2400 {
			t.Errorf("%s picked %d of 8000 times", k, n)
		}
	}
} // 登录方式与地址均衡
