package legacy

import (
	"context"
	"errors"
	"slices"

	"wejh-go/app/apiException"
	"wejh-go/app/application/sysconfig"
	"wejh-go/app/application/user"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// requireInitialized 按系统是否已初始化放行；状态不符时返回 NotInit（两个分组相同，与旧版一致）。
// 读取初始化标记时顺带预取加密密钥，供本次请求后续解密使用（同一次 Redis 往返）。
//
// 守卫同时确定业务代码使用的 context：处理函数一律传递 c.Request.Context()，不能传递 *gin.Context 本身，
// 因为 gin 会回收复用它，而数据库事务可能在请求结束后仍短暂读取 context。
// 与旧版一致，客户端提前断开不会取消已经开始的查询与写入。
func requireInitialized(store *sysconfig.Store, want bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		initialized, encryptKey, ok := store.Gate()
		if initialized != want {
			fail(c, apiException.NotInit, nil)
			return
		}
		ctx := context.WithoutCancel(c.Request.Context())
		if ok {
			ctx = sysconfig.WithEncryptKey(ctx, encryptKey)
		}
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	} // 校验初始化状态
} // 构造初始化状态守卫

// RequireInit 与旧版 midwares.CheckInit 一致：系统未初始化时返回 NotInit。
func RequireInit(store *sysconfig.Store) gin.HandlerFunc {
	return requireInitialized(store, true)
} // 已初始化分组的守卫

// RequireUninit 与旧版 midwares.CheckUninit 一致：系统已初始化时同样返回 NotInit。
func RequireUninit(store *sysconfig.Store) gin.HandlerFunc {
	return requireInitialized(store, false)
} // 初始化分组的守卫

// RequireLogin 与旧版 midwares.CheckLogin 一致：只检查会话中是否有用户 id，不查库。
func RequireLogin(c *gin.Context) {
	if sessions.Default(c).Get("id") == nil {
		fail(c, apiException.NotLogin, nil)
		return
	}
	c.Next()
} // 要求已登录

// requireUserType 复刻旧版管理员类中间件：取不到当前用户时 NotLogin，类型不在允许范围时 NotAdmin。
// 取到的用户保存在请求 context 中，处理函数用 adminUser 直接取用。
func requireUserType(users user.Service, allowed ...int) gin.HandlerFunc {
	return func(c *gin.Context) {
		u := loginUser(c, users)
		if u == nil {
			return
		}
		if !slices.Contains(allowed, u.Type) {
			fail(c, apiException.NotAdmin, nil)
			return
		}
		c.Next()
	} // 按用户类型放行
} // 构造用户类型守卫

// RequireAdmin 与旧版 midwares.CheckAdmin 一致：仅超级管理员。
func RequireAdmin(users user.Service) gin.HandlerFunc {
	return requireUserType(users, user.Admin)
} // 超级管理员守卫

// RequireLostAndFoundAdmin 与旧版 midwares.CheckLostAndFoundAdmin 一致：ForU、超级管理员、学生事务中心。
func RequireLostAndFoundAdmin(users user.Service) gin.HandlerFunc {
	return requireUserType(users, user.ForU, user.Admin, user.StudentAffairsCenter)
} // 失物招领管理员守卫

// RequireSuppliesAdmin 与旧版 midwares.CheckSuppliesAdmin 一致：学生事务中心、超级管理员。
func RequireSuppliesAdmin(users user.Service) gin.HandlerFunc {
	return requireUserType(users, user.StudentAffairsCenter, user.Admin)
} // 物资管理员守卫

// ErrHandler 与旧版 midwares.ErrHandler 一致：请求结束后若有错误，apiException 原样输出，其余记日志并输出 ServerError。
func ErrHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) == 0 {
			return
		}
		err := c.Errors.Last().Err
		if err == nil {
			return
		}
		var apiErr *apiException.Error
		if !errors.As(err, &apiErr) {
			apiErr = apiException.ServerError
			zap.L().Error("Unknown Error Occurred", zap.Error(err))
		}
		writeError(c, apiErr)
	} // 统一输出错误
} // 错误处理中间件

// HandleNotFound 与旧版 midwares.HandleNotFound 一致：记录 404 日志并返回 NotFound。
func HandleNotFound(c *gin.Context) {
	zap.L().Warn("404 Not Found",
		zap.String("path", c.Request.URL.Path),
		zap.String("method", c.Request.Method),
	)
	writeError(c, apiException.NotFound)
} // 404 处理
