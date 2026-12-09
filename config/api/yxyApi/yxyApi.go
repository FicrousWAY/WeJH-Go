package yxyApi

import "wejh-go/config/config"

// YxyHost 是易校园服务地址；由 Load 在启动时读取一次（与旧版包级初始化一样，运行中修改配置不会生效）。
var YxyHost string

// Load 读取易校园服务地址，必须在配置加载之后、处理请求之前调用。
func Load() {
	YxyHost = config.Config.GetString("biz.yxy.host")
} // 读取易校园服务地址

type YxyApi string

const (
	SecurityToken          YxyApi = "api/v1/login/security-token"
	SendVerificationCode   YxyApi = "api/v1/login/send-code"
	LoginByCode            YxyApi = "api/v1/login/code"
	SlientLogin            YxyApi = "api/v1/login/silent"
	CardBalance            YxyApi = "api/v1/card/balance"
	ConsumptionRecords     YxyApi = "api/v1/card/consumption-records"
	ElectricityBalance     YxyApi = "api/v1/electricity/surplus"
	RechargeRecords        YxyApi = "api/v1/electricity/recharge-records"
	ElectricityConsumption YxyApi = "api/v1/electricity/usage-records"
	BusInfo                YxyApi = "api/v1/bus/info"
	BusAnnouncement        YxyApi = "api/v1/bus/announcement"
)
