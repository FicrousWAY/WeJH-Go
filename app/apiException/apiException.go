// Package apiException 定义旧版协议的业务错误码与文案。
// 只包含错误值，不依赖 HTTP 框架，外部服务客户端与适配层都可以引用；输出为响应由 app/compat/legacy 完成。
package apiException

import (
	"net/http"

	"go.uber.org/zap/zapcore"
)

// Error 是一个业务错误；Level 决定适配层记录它时使用的日志级别。
type Error struct {
	Code  int
	Msg   string
	Level zapcore.Level
}

var (
	ServerError               = NewError(200500, zapcore.ErrorLevel, "系统异常，请稍后重试!")
	OpenIDError               = NewError(200500, zapcore.ErrorLevel, "系统异常，请稍后重试!")
	ParamError                = NewError(200501, zapcore.InfoLevel, "参数错误")
	NotAdmin                  = NewError(200502, zapcore.InfoLevel, "该用户无管理员权限")
	UserNotFind               = NewError(200503, zapcore.InfoLevel, "该用户不存在")
	NotLogin                  = NewError(200503, zapcore.InfoLevel, "未登录")
	NoThatPasswordOrWrong     = NewError(200504, zapcore.InfoLevel, "密码错误")
	HttpTimeout               = NewError(200505, zapcore.ErrorLevel, "系统异常，请稍后重试!")
	RequestError              = NewError(200506, zapcore.ErrorLevel, "系统异常，请稍后重试!")
	NotBindYxy                = NewError(200507, zapcore.InfoLevel, "该手机号或用户未绑定或未注册易校园")
	UserAlreadyExisted        = NewError(200508, zapcore.InfoLevel, "该用户已激活")
	WrongVerificationCode     = NewError(200509, zapcore.InfoLevel, "手机验证码错误，错误3次将锁定15分钟")
	StudentNumAndIidError     = NewError(200510, zapcore.InfoLevel, "该学号或身份证不存在或者不匹配，请重新输入")
	PwdError                  = NewError(200511, zapcore.InfoLevel, "密码长度必须在6~20位之间")
	ReactiveError             = NewError(200512, zapcore.InfoLevel, "该通行证已经存在，请重新输入")
	StudentIdError            = NewError(200513, zapcore.InfoLevel, "学号格式不正确，请重新输入")
	YxySessionExpired         = NewError(200514, zapcore.InfoLevel, "一卡通登陆过期，请重新登陆")
	WrongPhoneNum             = NewError(200517, zapcore.InfoLevel, "手机号格式不正确")
	ImgTypeError              = NewError(200518, zapcore.InfoLevel, "图片类型有误")
	PersonalInfoNotFill       = NewError(200519, zapcore.InfoLevel, "请先填写个人基本信息")
	StockNotEnough            = NewError(200520, zapcore.InfoLevel, "物资库存不足")
	RecordAlreadyExisted      = NewError(200521, zapcore.InfoLevel, "该用户已经申请过该物资")
	RecordAlreadyRejected     = NewError(200522, zapcore.InfoLevel, "含有已经被驳回的申请，请重新选择")
	NotBorrowingRecord        = NewError(200523, zapcore.InfoLevel, "含有非借用中的记录，请重新选择")
	SendVerificationCodeLimit = NewError(200524, zapcore.InfoLevel, "短信发送超限，请1分钟后再试")
	CampusMismatch            = NewError(200525, zapcore.InfoLevel, "暂无该校区绑定信息")
	OAuthNotUpdate            = NewError(200526, zapcore.InfoLevel, "统一身份认证密码未更新")
	NoApiAvailable            = NewError(200527, zapcore.InfoLevel, "正方相关服务暂不可用")
	NotBindCard               = NewError(200528, zapcore.InfoLevel, "请先在易校园APP绑定浙工大校园卡")
	UpdateSame                = NewError(200529, zapcore.InfoLevel, "密码不能与原密码一致")
	NotInit                   = NewError(200404, zapcore.WarnLevel, http.StatusText(http.StatusNotFound))
	NotFound                  = NewError(200404, zapcore.WarnLevel, http.StatusText(http.StatusNotFound))
)

func (e *Error) Error() string {
	return e.Msg
} // 实现 error 接口，返回错误信息

func NewError(Code int, level zapcore.Level, msg string) *Error {
	return &Error{
		Code:  Code,
		Msg:   msg,
		Level: level,
	}
} // 创建业务错误
