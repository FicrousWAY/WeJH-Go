package legacy

import (
	"errors"

	"wejh-go/app/apiException"
	"wejh-go/app/application/user"
	"wejh-go/app/application/yxy"
	"wejh-go/app/utils"

	"github.com/gin-gonic/gin"
)

// 以下请求体与旧版 yxyController 一致（无 binding 规则）。
type busInfoQuery struct {
	Search string `form:"search"`
}
type busAnnouncementQuery struct {
	Page     int `form:"page" default:"1"`
	PageSize int `form:"page_size" default:"10"`
}
type cardRecordForm struct {
	QueryTime string `json:"queryTime"`
}
type elecRecordForm struct {
	Page   string `form:"page" json:"page"`
	Campus string `form:"campus" json:"campus"`
}
type campusQuery struct {
	Campus string `form:"campus"`
}

// subscriptionDTO 复刻旧版 models.LowBatteryAlertSubscription 的 JSON（threshold 拼写为 threshhold）。
type subscriptionDTO struct {
	ID        int    `json:"id"`
	UserID    int    `json:"user_id"`
	Campus    string `json:"campus"`
	Threshold int    `json:"threshhold"`
	Count     int    `json:"count"`
}

// yxyResult 输出易校园结果：PassThrough 错误原样返回，其他错误为系统异常。
func yxyResult(c *gin.Context, data interface{}, err error) {
	var pass yxy.PassThrough
	switch {
	case errors.As(err, &pass):
		apiException.AbortWithError(c, pass.Err)
	case err != nil:
		apiException.AbortWithException(c, apiException.ServerError, err)
	default:
		utils.JsonSuccessResponse(c, data)
	}
} // 输出易校园结果

// withUser 检查登录后执行查询并输出结果。
func withUser(c *gin.Context, users user.Service, query func(u *user.User) (interface{}, error)) {
	u, err := currentUser(c, users)
	if err != nil {
		apiException.AbortWithException(c, apiException.NotLogin, err)
		return
	}
	data, err := query(u)
	yxyResult(c, data, err)
} // 登录后查询

// GetBusInfo 适配 GET /api/func/bus/info。
func GetBusInfo(svc yxy.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req busInfoQuery
		if err := c.ShouldBindQuery(&req); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		data, err := svc.BusInfo(req.Search)
		yxyResult(c, data, err)
	} // 查询校车信息
} // 适配旧版校车信息

// GetBusAnnouncement 适配 GET /api/func/bus/announcement。
func GetBusAnnouncement(svc yxy.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req busAnnouncementQuery
		if err := c.ShouldBindQuery(&req); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		data, err := svc.BusAnnouncement(req.Page, req.PageSize)
		yxyResult(c, data, err)
	} // 查询校车公告
} // 适配旧版校车公告

// GetCardBalance 适配 GET /api/func/card/balance。
func GetCardBalance(svc yxy.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		withUser(c, users, func(u *user.User) (interface{}, error) { return svc.CardBalance(c, u) }) // 校园卡余额
	} // 查询校园卡余额
} // 适配旧版校园卡余额

// GetCardRecord 适配 POST /api/func/card/record；先解码请求体，再检查登录。
func GetCardRecord(svc yxy.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm cardRecordForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		withUser(c, users, func(u *user.User) (interface{}, error) { return svc.CardRecords(c, u, postForm.QueryTime) }) // 消费记录
	} // 查询校园卡消费记录
} // 适配旧版校园卡消费记录

// GetElecBalance 适配 GET /api/func/electricity/balance。
func GetElecBalance(svc yxy.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var q campusQuery
		if err := c.ShouldBindQuery(&q); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		withUser(c, users, func(u *user.User) (interface{}, error) { return svc.ElecBalance(c, u, q.Campus) }) // 电费余额
	} // 查询电费余额
} // 适配旧版电费余额

// GetElecRechargeRecords 适配 POST /api/func/electricity/record。
func GetElecRechargeRecords(svc yxy.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm elecRecordForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		withUser(c, users, func(u *user.User) (interface{}, error) {
			return svc.ElecRechargeRecords(c, u, postForm.Campus, postForm.Page)
		}) // 充值记录
	} // 查询电费充值记录
} // 适配旧版电费充值记录

// GetElecConsumptionRecords 适配 GET /api/func/electricity/consumption。
func GetElecConsumptionRecords(svc yxy.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var q campusQuery
		if err := c.ShouldBindQuery(&q); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		withUser(c, users, func(u *user.User) (interface{}, error) { return svc.ElecConsumptionRecords(c, u, q.Campus) }) // 用电记录
	} // 查询电费使用记录
} // 适配旧版电费使用记录

// SubscribeLowBatteryAlert 适配 POST /api/func/electricity/subscription；与旧版一致，不读取请求体。
func SubscribeLowBatteryAlert(svc yxy.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		withUser(c, users, func(u *user.User) (interface{}, error) { return nil, svc.Subscribe(c, u) }) // 订阅
	} // 订阅低电量提醒
} // 适配旧版订阅低电量提醒

// GetLowBatteryAlertSubscription 适配 GET /api/func/electricity/subscription。
func GetLowBatteryAlertSubscription(svc yxy.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var q campusQuery
		if err := c.ShouldBindQuery(&q); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		withUser(c, users, func(u *user.User) (interface{}, error) {
			sub, err := svc.Subscription(c, u, q.Campus)
			if err != nil {
				return nil, err
			}
			return subscriptionDTO(sub), nil
		}) // 查询订阅
	} // 查询低电量提醒订阅
} // 适配旧版查询低电量提醒订阅
