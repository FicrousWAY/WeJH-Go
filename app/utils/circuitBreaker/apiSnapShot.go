package circuitBreaker

import (
	"time"
)

type ApiSnapShot struct {
	State      State
	ErrCount   Counter
	TotalCount Counter
	AccessLast time.Time
}

func NewApiSnapShot() *ApiSnapShot {
	return &ApiSnapShot{
		State:      Closed,
		ErrCount:   &atomicCounter{},
		TotalCount: &atomicCounter{},
		AccessLast: time.Time{},
	}
} // 创建接口状态快照

func (a *ApiSnapShot) Fail() bool {
	a.ErrCount.Add(1)
	a.TotalCount.Add(1)
	if a.ErrCount.Get() > 50 && a.State == Closed {
		a.State = Open
		return true
	}
	return false
} // 记录一次失败；错误超过 50 次且处于闭合状态时熔断，返回是否刚熔断

func (a *ApiSnapShot) Success() {
	a.ErrCount.Zero()
	a.State = Closed
	a.AccessLast = time.Now()
} // 记录一次成功并恢复状态

type State int32

func (s State) String() string {
	switch s {
	case Open:
		return "OPEN"
	case HalfOpen:
		return "HALF_OPEN"
	case Closed:
		return "CLOSED"
	}
	return "INVALID"
} // 返回状态名称

const (
	Open State = iota
	HalfOpen
	Closed
)
