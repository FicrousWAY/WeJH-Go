package legacy

import (
	"errors"
	"time"

	"wejh-go/app/apiException"
	"wejh-go/app/application/supplies"
	"wejh-go/app/application/user"
	"wejh-go/app/utils"

	"github.com/gin-gonic/gin"
)

// 以下请求体与旧版 suppliesController/borrowRecord.go 中的定义逐字段一致（含 binding 规则）。
type userBorrowQuery struct {
	Campus uint8 `form:"campus" binding:"required"`
	Status int   `form:"status" binding:"required"`
}
type applyBorrowForm struct {
	SuppliesID int  `json:"supplies_id" binding:"required"`
	Count      uint `json:"count" binding:"required"`
}
type cancelBorrowQuery struct {
	BorrowID int `form:"borrow_id" binding:"required"`
}

// userBorrowDTO 复刻旧版 GetBorrowRecordResponse 的 JSON 字段名与顺序。
type userBorrowDTO struct {
	ID         int       `json:"id"`
	Count      uint      `json:"count"`
	Status     int       `json:"status"`
	Campus     uint8     `json:"campus"`
	Name       string    `json:"name"`
	Img        string    `json:"img"`
	Kind       string    `json:"kind"`
	Spec       string    `json:"spec"`
	ApplyTime  time.Time `json:"apply_time"`
	BorrowTime time.Time `json:"borrow_time"`
	ReturnTime time.Time `json:"return_time"`
}

// GetBorrowRecord 适配 GET /api/func/supplies-borrow/borrow；先检查登录，再校验参数。
//
//	@Summary		查询本人借用记录
//	@Description	先检查登录再校验参数；campus 与 status 必填（非 0）。未发生的时间为 0001-01-01T00:00:00Z。
//	@Tags			supplies
//	@Produce		json
//	@Param			campus	query		int	true	"校区"
//	@Param			status	query		int	true	"状态"
//	@Success		200		{object}	Envelope{data=[]userBorrowDTO}
//	@x-error-codes	[200404,200500,200501,200503]
//	@x-auth			"login"
//	@x-init-state	"initialized"
//	@Router			/func/supplies-borrow/borrow [get]
func GetBorrowRecord(svc supplies.BorrowService, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		u, err := currentUser(c, users)
		if err != nil {
			apiException.AbortWithException(c, apiException.NotLogin, err)
			return
		}
		var data userBorrowQuery
		if err := c.ShouldBindQuery(&data); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		list, err := svc.ListForUser(c, data.Campus, data.Status, u.StudentID)
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		out := make([]userBorrowDTO, 0, len(list))
		for _, b := range list {
			r := b.Record
			out = append(out, userBorrowDTO{ID: r.ID, Count: r.Count, Status: r.Status, Campus: r.Campus, Name: b.Supply.Name,
				Img: b.Supply.Img, Kind: b.Supply.Kind, Spec: b.Supply.Spec, ApplyTime: r.ApplyTime, BorrowTime: r.BorrowTime, ReturnTime: r.ReturnTime})
		}
		utils.JsonSuccessResponse(c, out)
	} // 当前用户的借用记录
} // 适配旧版借用记录列表

// ApplyBorrow 适配 POST /api/func/supplies-borrow/borrow；与旧版一致，先检查登录与个人信息，再校验请求体。
//
//	@Summary		申请借用物资
//	@Description	先检查登录与个人信息（未填写返回 200519），再校验请求体。库存不足返回 200520；已申请过同一物资返回 200521。已存个人信息中的联系方式无法解密时，旧版 panic，返回 HTTP 500 且正文为空。成功时 data 为 null。
//	@Tags			supplies
//	@Accept			json
//	@Produce		json
//	@Param			body	body		applyBorrowForm	true	"物资与数量"
//	@Success		200		{object}	Envelope
//	@Failure		500		{string}	string	"旧版 panic：HTTP 500，正文为空"
//	@x-error-codes	[200404,200500,200501,200503,200519,200520,200521]
//	@x-auth			"login"
//	@x-init-state	"initialized"
//	@Router			/func/supplies-borrow/borrow [post]
func ApplyBorrow(svc supplies.BorrowService, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		u, err := currentUser(c, users)
		if err != nil {
			apiException.AbortWithException(c, apiException.NotLogin, err)
			return
		}
		applicant, err := svc.Applicant(c, u.StudentID)
		if errors.Is(err, supplies.ErrPersonalInfoMissing) {
			apiException.AbortWithException(c, apiException.PersonalInfoNotFill, err)
			return
		}
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		var data applyBorrowForm
		if err := c.ShouldBindJSON(&data); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		err = svc.Apply(c, applicant, data.SuppliesID, data.Count)
		switch {
		case errors.Is(err, supplies.ErrStockNotEnough):
			apiException.AbortWithException(c, apiException.StockNotEnough, nil)
		case errors.Is(err, supplies.ErrRecordExists):
			apiException.AbortWithException(c, apiException.RecordAlreadyExisted, nil)
		case err != nil:
			apiException.AbortWithException(c, apiException.ServerError, err)
		default:
			utils.JsonSuccessResponse(c, nil)
		}
	} // 申请借用
} // 适配旧版申请借用

// CancelBorrow 适配 DELETE /api/func/supplies-borrow/borrow?borrow_id=；非本人或非未审核记录与旧版一样返回系统异常。
//
//	@Summary		取消借用申请
//	@Description	先检查登录再校验参数。记录不属于本人或不在待审核状态时返回 200500（旧版行为）。成功时 data 为 null。
//	@Tags			supplies
//	@Produce		json
//	@Param			borrow_id	query		int	true	"借用记录 ID"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200503]
//	@x-auth			"login"
//	@x-init-state	"initialized"
//	@Router			/func/supplies-borrow/borrow [delete]
func CancelBorrow(svc supplies.BorrowService, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		u, err := currentUser(c, users)
		if err != nil {
			apiException.AbortWithException(c, apiException.NotLogin, err)
			return
		}
		var data cancelBorrowQuery
		if err := c.ShouldBindQuery(&data); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		if err := svc.Cancel(c, u.StudentID, data.BorrowID); err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 取消借用
} // 适配旧版取消借用
