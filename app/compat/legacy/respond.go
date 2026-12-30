package legacy

import (
	"errors"
	"net/http"

	"wejh-go/app/apiException"
	"wejh-go/app/application/user"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// 本文件汇总全部适配器共用的协议步骤：输出信封、按业务错误中止、解码请求、取当前用户。

// successCode 是旧版表示成功的业务码。
const successCode = 1

// Envelope 是旧版统一响应信封，字段按键的字母序排列（旧版由 map 输出，键同样按字母序）。
// 成功时 code=1、msg="OK"；业务错误时 HTTP 状态仍为 200，code 为错误码、data 为 null。
type Envelope struct {
	Code int    `json:"code" example:"1"`                                  // 业务状态码：1 表示成功，其余见错误码表
	Data any    `json:"data" swaggertype:"object" extensions:"x-nullable"` // 业务数据；错误时为 null
	Msg  string `json:"msg" example:"OK"`                                  // 提示信息
}

// success 输出成功响应。
func success(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Envelope{Code: successCode, Data: data, Msg: "OK"})
} // 输出成功响应

// writeError 输出业务错误信封：HTTP 状态为 200，data 为 null。
func writeError(c *gin.Context, apiErr *apiException.Error) {
	c.JSON(http.StatusOK, Envelope{Code: apiErr.Code, Msg: apiErr.Msg})
} // 输出错误响应

// fail 记录日志并以指定的业务错误中止请求；err 是只写入日志的原始错误，可以为 nil。
func fail(c *gin.Context, apiErr *apiException.Error, err error) {
	zap.L().Log(apiErr.Level, apiErr.Msg,
		zap.Int("error_code", apiErr.Code),
		zap.String("path", c.Request.URL.Path),
		zap.String("method", c.Request.Method),
		zap.String("ip", c.ClientIP()),
		zap.Error(err),
	)
	_ = c.AbortWithError(http.StatusOK, apiErr)
} // 以业务错误中止请求

// failErr 以 err 中止请求：本身是业务错误时原样返回，其余为系统异常。
func failErr(c *gin.Context, err error) {
	var apiErr *apiException.Error
	if errors.As(err, &apiErr) {
		fail(c, apiErr, nil)
		return
	}
	fail(c, apiException.ServerError, err)
} // 以任意错误中止请求

// reply 是大多数接口的收尾：err 为空时输出 data，否则为系统异常。
func reply(c *gin.Context, data any, err error) {
	if err != nil {
		fail(c, apiException.ServerError, err)
		return
	}
	success(c, data)
} // 输出结果或系统异常

// bindJSON 解码并校验 JSON 请求体；失败时返回参数错误与 false。
func bindJSON(c *gin.Context, form any) bool {
	if err := c.ShouldBindJSON(form); err != nil {
		fail(c, apiException.ParamError, err)
		return false
	}
	return true
} // 解码请求体

// bindQuery 解码并校验查询参数；失败时返回参数错误与 false。
func bindQuery(c *gin.Context, form any) bool {
	if err := c.ShouldBindQuery(form); err != nil {
		fail(c, apiException.ParamError, err)
		return false
	}
	return true
} // 解码查询参数

// currentUserKey 是当前用户在请求 context 中的键。
const currentUserKey = "legacy.currentUser"

var errNoSession = errors.New("no valid session")

// currentUser 由 Cookie 会话取当前用户，同一请求内只查询一次（管理员守卫与处理函数共用结果）。
// 会话中没有 id，或查询失败时返回错误。只有用户确实不存在时才清除会话中的 id；
// 旧版 sessionServices.GetUserSession 遇到任何错误都会清除，数据库短暂出错就会让用户掉线（D-057 修复 Q-007）。
func currentUser(c *gin.Context, users user.Service) (*user.User, error) {
	if u, ok := c.Get(currentUserKey); ok {
		return u.(*user.User), nil
	}
	webSession := sessions.Default(c)
	id := webSession.Get("id")
	if id == nil {
		return nil, errNoSession
	}
	u, err := users.GetByID(c.Request.Context(), id.(int))
	if errors.Is(err, user.ErrNotFound) {
		webSession.Delete("id")
		_ = webSession.Save()
	}
	if err != nil {
		return nil, err
	}
	c.Set(currentUserKey, u)
	return u, nil
} // 取当前用户

// loginUser 取当前用户；未登录时返回未登录错误与 nil。
func loginUser(c *gin.Context, users user.Service) *user.User {
	u, err := currentUser(c, users)
	if err != nil {
		fail(c, apiException.NotLogin, err)
		return nil
	}
	return u
} // 要求已登录

// adminUser 返回管理员守卫已经取到的当前用户；只能用在 RequireAdmin 等守卫之后的处理函数中。
func adminUser(c *gin.Context) *user.User {
	return c.MustGet(currentUserKey).(*user.User)
} // 取守卫放行的管理员
