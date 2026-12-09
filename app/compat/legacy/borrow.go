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
