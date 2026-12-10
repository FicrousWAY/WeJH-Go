package legacy

import (
	"errors"
	"math"
	"time"

	"wejh-go/app/apiException"
	"wejh-go/app/application/supplies"
	"wejh-go/app/application/user"
	"wejh-go/app/utils"

	"github.com/gin-gonic/gin"
)

// 以下请求体与旧版 suppliesController/borrowRecord.go 管理端部分逐字段一致（含 binding 规则）。
type adminRecordQuery struct {
	PageNum      int    `form:"page_num" binding:"required"`
	PageSize     int    `form:"page_size" binding:"required"`
	Campus       uint8  `form:"campus"`
	ID           int    `form:"id" `
	StudentID    string `form:"student_id" `
	SuppliesName string `form:"supplies_name"`
	Spec         string `form:"spec"`
	Status       int    `form:"status" binding:"oneof=0 1 2 3 4"`
	Choice       int    `form:"choice" binding:"oneof=0 1 2"`
}
type checkRecordForm struct {
	SuppliesCheck int `json:"supplies_check" binding:"required,oneof=1 2"`
	ID            int `json:"id" binding:"required"`
}
type batchCheckRecordForm struct {
	SuppliesCheck int   `json:"supplies_check" binding:"required,oneof=1 2"`
	IDs           []int `json:"ids" binding:"required"`
}
type recordIDForm struct {
	ID int `json:"id" binding:"required"`
}
type returnRecordForm struct {
	ID             int `json:"id" binding:"required"`
	SuppliesReturn int `json:"supplies_return" binding:"required,oneof=1 2"`
}
type batchReturnRecordForm struct {
	SuppliesReturn int   `json:"supplies_return" binding:"required,oneof=1 2"`
	IDs            []int `json:"ids" binding:"required"`
}
type updateRecordForm struct {
	ID        int    `json:"id" binding:"required"`
	Name      string `json:"name" binding:"required"`
	Gender    string `json:"gender" binding:"required"`
	College   string `json:"college" binding:"required"`
	Dormitory string `json:"dormitory" binding:"required"`
	Contact   string `json:"contact" binding:"required"`
	SupplisID int    `json:"supplies_id" binding:"required"`
	Count     uint   `json:"count" binding:"required"`
}

// adminRecordDTO 复刻旧版 GetSuppliesRecordByAdminResponse 的 JSON 字段名与顺序。
type adminRecordDTO struct {
	ID           int       `json:"id"`
	Name         string    `json:"name"`
	StudentID    string    `json:"student_id"`
	Gender       string    `json:"gender"`
	College      string    `json:"college"`
	Dormitory    string    `json:"dormitory"`
	Contact      string    `json:"contact"`
	SuppliesID   int       `json:"supplies_id"`
	SuppliesName string    `json:"supplies_name"`
	Kind         string    `json:"kind"`
	Spec         string    `json:"spec"`
	Count        uint      `json:"count"`
	ApplyTime    time.Time `json:"apply_time"`
	BorrowTime   time.Time `json:"borrow_time"`
	ReturnTime   time.Time `json:"return_time"`
	Status       int       `json:"status"`
}

// borrowAdminOK 与旧版各管理端接口一致：先检查登录，再要求管理员或学生事务大厅（否则系统异常）。
func borrowAdminOK(c *gin.Context, users user.Service) bool {
	u, err := currentUser(c, users)
	if err != nil {
		apiException.AbortWithException(c, apiException.NotLogin, err)
		return false
	}
	if !supplies.IsSuppliesAdminType(u.Type) {
		apiException.AbortWithException(c, apiException.ServerError, nil)
		return false
	}
	return true
} // 管理端鉴权

// borrowAdminError 把管理端借用错误映射回旧版 apiException。
func borrowAdminError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, supplies.ErrAlreadyRejected):
		apiException.AbortWithException(c, apiException.RecordAlreadyRejected, nil)
	case errors.Is(err, supplies.ErrStockNotEnough):
		apiException.AbortWithException(c, apiException.StockNotEnough, nil)
	case errors.Is(err, supplies.ErrNotBorrowing):
		apiException.AbortWithException(c, apiException.NotBorrowingRecord, nil)
	case errors.Is(err, supplies.ErrRecordExists):
		apiException.AbortWithException(c, apiException.RecordAlreadyExisted, nil)
	case errors.Is(err, supplies.ErrInvalidStatus), errors.Is(err, supplies.ErrNotPending), errors.Is(err, supplies.ErrNotRejected),
		errors.Is(err, supplies.ErrNotReturned), errors.Is(err, supplies.ErrIDCountMismatch), errors.Is(err, supplies.ErrApplyLookupError):
		apiException.AbortWithException(c, apiException.ServerError, nil)
	default:
		apiException.AbortWithException(c, apiException.ServerError, err)
	}
} // 映射管理端借用错误

// bindThen 解码 JSON 请求体，再做管理端鉴权；两步都通过时返回 true。
func bindThen(c *gin.Context, users user.Service, form interface{}) bool {
	if err := c.ShouldBindJSON(form); err != nil {
		apiException.AbortWithException(c, apiException.ParamError, err)
		return false
	}
	return borrowAdminOK(c, users)
} // 解码并鉴权

// respond 在 err 为空时输出成功，否则映射错误。
func respond(c *gin.Context, err error) {
	if err != nil {
		borrowAdminError(c, err)
		return
	}
	utils.JsonSuccessResponse(c, nil)
} // 输出结果

// GetSuppliesRecordByAdmin 适配 GET /api/stuac/supplies-borrow/record。
//
//	@Summary		管理端借用记录列表
//	@Description	page_num、page_size 必填；status 取 0–4，choice 取 0–2。
//	@Tags			stuac
//	@Produce		json
//	@Param			page_num	query		int	true	"页码"
//	@Param			page_size	query		int	true	"每页条数"
//	@Param			campus	query		int	false	"校区"
//	@Param			id	query		int	false	"记录 ID"
//	@Param			student_id	query		string	false	"学号"
//	@Param			supplies_name	query		string	false	"物资名称"
//	@Param			spec	query		string	false	"规格"
//	@Param			status	query		int	false	"状态"
//	@Param			choice	query		int	false	"筛选"
//	@Success		200		{object}	Envelope{data=adminRecordPageDTO}
//	@x-error-codes	[200404,200500,200501,200502,200503]
//	@x-auth			"stuac"
//	@x-init-state	"initialized"
//	@Router			/stuac/supplies-borrow/record [get]
func GetSuppliesRecordByAdmin(svc supplies.AdminBorrowService, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data adminRecordQuery
		if err := c.ShouldBindQuery(&data); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		if !borrowAdminOK(c, users) {
			return
		}
		list, total, err := svc.Records(c, supplies.AdminRecordQuery{PageNum: data.PageNum, PageSize: data.PageSize, Status: data.Status,
			Choice: data.Choice, ID: data.ID, Campus: data.Campus, StudentID: data.StudentID, SuppliesName: data.SuppliesName, Spec: data.Spec})
		if err != nil {
			borrowAdminError(c, err)
			return
		}
		out := make([]adminRecordDTO, 0, len(list))
		for _, r := range list {
			j := r.Joined
			out = append(out, adminRecordDTO{ID: r.Real.ID, Name: r.Real.Name, StudentID: j.StudentID, Gender: j.Gender, College: j.College,
				Dormitory: j.Dormitory, Contact: j.Contact, SuppliesID: j.SuppliesID, SuppliesName: r.Supply.Name, Kind: r.Supply.Kind,
				Spec: r.Supply.Spec, Count: j.Count, ApplyTime: j.ApplyTime, BorrowTime: j.BorrowTime, ReturnTime: j.ReturnTime, Status: j.Status})
		}
		utils.JsonSuccessResponse(c, gin.H{
			"total_page_num": math.Ceil(float64(total) / float64(data.PageSize)),
			"data":           out,
		})
	} // 管理端借用记录列表
} // 适配旧版管理端借用记录列表

// CheckRecordByAdmin 适配 POST /api/stuac/supplies-borrow/supplies-check。
//
//	@Summary		审批借用申请
//	@Description	supplies_check 为 1 通过、2 驳回。库存不足返回 200520；已驳回返回 200522；状态不符返回 200500。成功时 data 为 null。
//	@Tags			stuac
//	@Accept			json
//	@Produce		json
//	@Param			body	body		checkRecordForm	true	"审批"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200502,200503,200520,200522]
//	@x-auth			"stuac"
//	@x-init-state	"initialized"
//	@Router			/stuac/supplies-borrow/supplies-check [post]
func CheckRecordByAdmin(svc supplies.AdminBorrowService, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data checkRecordForm
		if bindThen(c, users, &data) {
			respond(c, svc.Check(c, data.ID, data.SuppliesCheck == 1))
		}
	} // 单条审批
} // 适配旧版单条审批

// BatchCheckRecordByAdmin 适配 POST /api/stuac/supplies-borrow/batch-supplies-check。
//
//	@Summary		批量审批借用申请
//	@Description	库存不足返回 200520；含已驳回记录返回 200522；状态不符或 ID 数量不符返回 200500。成功时 data 为 null。
//	@Tags			stuac
//	@Accept			json
//	@Produce		json
//	@Param			body	body		batchCheckRecordForm	true	"批量审批"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200502,200503,200520,200522]
//	@x-auth			"stuac"
//	@x-init-state	"initialized"
//	@Router			/stuac/supplies-borrow/batch-supplies-check [post]
func BatchCheckRecordByAdmin(svc supplies.AdminBorrowService, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data batchCheckRecordForm
		if bindThen(c, users, &data) {
			respond(c, svc.BatchCheck(c, data.IDs, data.SuppliesCheck == 1))
		}
	} // 批量审批
} // 适配旧版批量审批

// CancelRejectRecordByAdmin 适配 POST /api/stuac/supplies-borrow/cancel-reject。
//
//	@Summary		取消驳回
//	@Description	记录不是已驳回状态时返回 200500。成功时 data 为 null。
//	@Tags			stuac
//	@Accept			json
//	@Produce		json
//	@Param			body	body		recordIDForm	true	"记录 ID"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200502,200503]
//	@x-auth			"stuac"
//	@x-init-state	"initialized"
//	@Router			/stuac/supplies-borrow/cancel-reject [post]
func CancelRejectRecordByAdmin(svc supplies.AdminBorrowService, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data recordIDForm
		if bindThen(c, users, &data) {
			respond(c, svc.CancelReject(c, data.ID))
		}
	} // 取消驳回
} // 适配旧版取消驳回

// ReturnRecordByAdmin 适配 POST /api/stuac/supplies-borrow/supplies-return。
//
//	@Summary		确认归还
//	@Description	supplies_return 为 1 已归还、2 未归还。记录不在借用中返回 200523。成功时 data 为 null。
//	@Tags			stuac
//	@Accept			json
//	@Produce		json
//	@Param			body	body		returnRecordForm	true	"归还"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200502,200503,200523]
//	@x-auth			"stuac"
//	@x-init-state	"initialized"
//	@Router			/stuac/supplies-borrow/supplies-return [post]
func ReturnRecordByAdmin(svc supplies.AdminBorrowService, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data returnRecordForm
		if bindThen(c, users, &data) {
			respond(c, svc.Return(c, data.ID, data.SuppliesReturn == 1))
		}
	} // 归还清点
} // 适配旧版归还清点

// BatchReturnRecordByAdmin 适配 POST /api/stuac/supplies-borrow/batch-supplies-return。
//
//	@Summary		批量确认归还
//	@Description	含非借用中记录返回 200523；ID 数量不符返回 200500。成功时 data 为 null。
//	@Tags			stuac
//	@Accept			json
//	@Produce		json
//	@Param			body	body		batchReturnRecordForm	true	"批量归还"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200502,200503,200523]
//	@x-auth			"stuac"
//	@x-init-state	"initialized"
//	@Router			/stuac/supplies-borrow/batch-supplies-return [post]
func BatchReturnRecordByAdmin(svc supplies.AdminBorrowService, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data batchReturnRecordForm
		if bindThen(c, users, &data) {
			respond(c, svc.BatchReturn(c, data.IDs, data.SuppliesReturn == 1))
		}
	} // 批量归还清点
} // 适配旧版批量归还清点

// CancelReturnRecordByAdmin 适配 POST /api/stuac/supplies-borrow/supplies-cancel。
//
//	@Summary		取消归还
//	@Description	记录不是已归还状态时返回 200500。成功时 data 为 null。
//	@Tags			stuac
//	@Accept			json
//	@Produce		json
//	@Param			body	body		recordIDForm	true	"记录 ID"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200502,200503]
//	@x-auth			"stuac"
//	@x-init-state	"initialized"
//	@Router			/stuac/supplies-borrow/supplies-cancel [post]
func CancelReturnRecordByAdmin(svc supplies.AdminBorrowService, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data recordIDForm
		if bindThen(c, users, &data) {
			respond(c, svc.CancelReturn(c, data.ID))
		}
	} // 取消确认归还
} // 适配旧版取消确认归还

// UpdateRecordByAdmin 适配 PUT /api/stuac/supplies-borrow/supplies-update。
//
//	@Summary		修改借用记录
//	@Description	库存不足返回 200520；同一学生已申请过该物资返回 200521。成功时 data 为 null。
//	@Tags			stuac
//	@Accept			json
//	@Produce		json
//	@Param			body	body		updateRecordForm	true	"借用记录"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200502,200503,200520,200521]
//	@x-auth			"stuac"
//	@x-init-state	"initialized"
//	@Router			/stuac/supplies-borrow/supplies-update [put]
func UpdateRecordByAdmin(svc supplies.AdminBorrowService, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data updateRecordForm
		if bindThen(c, users, &data) {
			respond(c, svc.Update(c, supplies.UpdateRecordCommand{ID: data.ID, Name: data.Name, Gender: data.Gender, College: data.College,
				Dormitory: data.Dormitory, Contact: data.Contact, SuppliesID: data.SupplisID, Count: data.Count}))
		}
	} // 修改借用记录
} // 适配旧版修改借用记录
