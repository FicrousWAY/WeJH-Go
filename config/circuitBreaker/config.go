package circuitBreaker

import (
	"time"
	"wejh-go/config/config"
)

type LiveNessProbeConfig struct {
	StudentId     string
	OauthPassword string
	ZFPassword    string
	Duration      time.Duration
}

func GetLiveNessConfig() LiveNessProbeConfig {
	return LiveNessProbeConfig{
		StudentId:     config.Config.GetString("biz.zf_circuit.student_id"),
		OauthPassword: config.Config.GetString("biz.zf_circuit.oauth_password"),
		ZFPassword:    config.Config.GetString("biz.zf_circuit.zf_password"),
		Duration:      config.Config.GetDuration("biz.zf_circuit.duration"),
	}
} // 读取 biz.zf_circuit 探活配置

type LoadBalanceConfig struct {
	Apis []string
}

func GetLoadBalanceConfig() LoadBalanceConfig {
	return LoadBalanceConfig{
		Apis: config.Config.GetStringSlice("biz.zf_circuit.apis"),
	}
} // 读取 biz.zf_circuit 接口列表
