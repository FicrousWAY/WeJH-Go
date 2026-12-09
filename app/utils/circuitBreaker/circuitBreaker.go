package circuitBreaker

import (
	"sync"
	"wejh-go/config/api/funnelApi"
	cbConfig "wejh-go/config/circuitBreaker"
)

var CB CircuitBreaker

type CircuitBreaker struct {
	LB       LoadBalance
	SnapShot *sync.Map
}

func Init() {

	Probe = NewLiveNessProbe(cbConfig.GetLiveNessConfig())

	lb := LoadBalance{
		zfLB:    &randomLB{},
		oauthLB: &randomLB{},
	}
	snapShot := &sync.Map{}
	for _, api := range cbConfig.GetLoadBalanceConfig().Apis {
		oauthKey := api + string(funnelApi.Oauth)
		zfKey := api + string(funnelApi.ZF)

		oauthSnap := NewApiSnapShot()
		zfSnap := NewApiSnapShot()

		Probe.Add(api, funnelApi.Oauth)
		Probe.Add(api, funnelApi.ZF)

		snapShot.Store(oauthKey, oauthSnap)
		snapShot.Store(zfKey, zfSnap)
	}
	CB = CircuitBreaker{
		LB:       lb,
		SnapShot: snapShot,
	}
} // 初始化熔断器：负载均衡、接口快照，并把全部地址加入探活

func (c *CircuitBreaker) GetApi(zfFlag, oauthFlag bool) (string, funnelApi.LoginType, error) {
	return c.LB.Pick(zfFlag, oauthFlag)
} // 按可用登录方式选择 funnel 地址

func (c *CircuitBreaker) Fail(api string, loginType funnelApi.LoginType) {
	value, _ := c.SnapShot.Load(api + string(loginType))
	if value.(*ApiSnapShot).Fail() {
		c.LB.Remove(api, loginType)
		Probe.Add(api, loginType)
	}
} // 记录接口失败，必要时摘除并加入探活

func (c *CircuitBreaker) Success(api string, loginType funnelApi.LoginType) {
	value, _ := c.SnapShot.Load(api + string(loginType))
	value.(*ApiSnapShot).Success()
} // 记录接口成功
