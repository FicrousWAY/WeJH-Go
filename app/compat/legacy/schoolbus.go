package legacy

import (
	"time"

	"wejh-go/app/apiException"
	"wejh-go/app/application/schoolbus"
	"wejh-go/app/utils"

	"github.com/gin-gonic/gin"
)

// 以下请求体与旧版 adminController/schoolbus.go 一致：除 line 与 id 外标签拼写为 binging，因此不做校验。
type createSchoolBusForm struct {
	Line        string `json:"line" binding:"required"`
	Departure   string `json:"departure" binging:"required"`
	Destination string `json:"destination" binging:"required"`
	Type        int    `json:"type" binging:"required"`
	StartTime   string `json:"startTime" binging:"required"`
}
type updateSchoolBusForm struct {
	ID          int    `json:"id" binding:"required"`
	Line        string `json:"line" binding:"required"`
	Departure   string `json:"departure" binging:"required"`
	Destination string `json:"destination" binging:"required"`
	Type        int    `json:"type" binging:"required"`
	StartTime   string `json:"startTime" binging:"required"`
}
type deleteSchoolBusForm struct {
	ID int `json:"id" binding:"required"`
}

// CreateSchoolBus 适配 POST /api/admin/schoolbus/create；startTime 必须是 15:04:05 格式。
//
//	@Summary		新增校车班次
//	@Description	startTime 必须是 15:04:05 格式（否则 200501）；旧版标签拼写错误，除 line 外字段实际不校验。成功时 data 为 null。
//	@Tags			admin
//	@Accept			json
//	@Produce		json
//	@Param			body	body		createSchoolBusForm	true	"班次"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200502,200503]
//	@x-auth			"admin"
//	@x-init-state	"initialized"
//	@Router			/admin/schoolbus/create [post]
func CreateSchoolBus(svc schoolbus.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm createSchoolBusForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		if _, err := time.ParseInLocation("15:04:05", postForm.StartTime, time.Local); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		err := svc.Create(c, schoolbus.Bus{Line: postForm.Line, Departure: postForm.Departure, Destination: postForm.Destination,
			Type: postForm.Type, StartTime: postForm.StartTime})
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 新增班次
} // 适配旧版新增班次

// UpdateSchoolBus 适配 POST /api/admin/schoolbus/update。
//
//	@Summary		修改校车班次
//	@Description	startTime 必须是 15:04:05 格式（否则 200501）。成功时 data 为 null。
//	@Tags			admin
//	@Accept			json
//	@Produce		json
//	@Param			body	body		updateSchoolBusForm	true	"班次"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200502,200503]
//	@x-auth			"admin"
//	@x-init-state	"initialized"
//	@Router			/admin/schoolbus/update [post]
func UpdateSchoolBus(svc schoolbus.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm updateSchoolBusForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		if _, err := time.ParseInLocation("15:04:05", postForm.StartTime, time.Local); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		println(postForm.StartTime) // 旧版输出到标准错误
		err := svc.Update(c, schoolbus.Bus{ID: postForm.ID, Line: postForm.Line, Departure: postForm.Departure,
			Destination: postForm.Destination, Type: postForm.Type, StartTime: postForm.StartTime})
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 修改班次
} // 适配旧版修改班次

// DeleteSchoolBus 适配 POST /api/admin/schoolbus/delete。
//
//	@Summary		删除校车班次
//	@Description	成功时 data 为 null。
//	@Tags			admin
//	@Accept			json
//	@Produce		json
//	@Param			body	body		deleteSchoolBusForm	true	"班次 ID"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200502,200503]
//	@x-auth			"admin"
//	@x-init-state	"initialized"
//	@Router			/admin/schoolbus/delete [post]
func DeleteSchoolBus(svc schoolbus.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm deleteSchoolBusForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		if err := svc.Delete(c, postForm.ID); err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 删除班次
} // 适配旧版删除班次
