package wechat

import (
	"strings"
	"wejh-go/config/config"

	"go.uber.org/zap"
)

type wechatConfig struct {
	Driver    string
	AppId     string
	AppSecret string
}

func getConfigs() wechatConfig {

	wc := wechatConfig{}
	if !config.Config.IsSet("biz.wechat.appid") {
		zap.L().Fatal("Config Error")
	}
	if !config.Config.IsSet("biz.wechat.appsecret") {
		zap.L().Fatal("Config Error")
	}
	wc.AppId = config.Config.GetString("biz.wechat.appid")
	wc.AppSecret = config.Config.GetString("biz.wechat.appsecret")

	wc.Driver = string(Memory)
	if config.Config.IsSet("biz.wechat.driver") {
		wc.Driver = strings.ToLower(config.Config.GetString("biz.wechat.driver"))
	}
	return wc
} // 读取 biz.wechat 配置
