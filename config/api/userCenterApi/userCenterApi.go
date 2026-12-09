package userCenterApi

import "wejh-go/config/config"

// UserCenterHost 是统一用户中心服务地址；由 Load 在启动时读取一次（与旧版包级初始化一样，运行中修改配置不会生效）。
var UserCenterHost string

// Load 读取统一用户中心服务地址，必须在配置加载之后、处理请求之前调用。
func Load() {
	UserCenterHost = config.Config.GetString("biz.user_center.host")
} // 读取统一用户中心服务地址

type UserCenterApi string

const (
	UCRegWithoutVerify UserCenterApi = "api/activation/notVerify"
	UCReg              UserCenterApi = "api/activation"
	VerifyEmail        UserCenterApi = "api/verify/email"
	ReSendEmail        UserCenterApi = "api/email"
	Auth               UserCenterApi = "api/auth"
	RePass             UserCenterApi = "api/changePwd"
	RePassWithoutEmail UserCenterApi = "api/repass"
	DelAccount         UserCenterApi = "api/del"
)
