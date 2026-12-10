package legacy

import (
	"errors"
	"strconv"
	"time"

	"wejh-go/app/apiException"
	"wejh-go/app/application/notice"
	"wejh-go/app/application/user"
	"wejh-go/app/utils"

	"github.com/gin-gonic/gin"
)

// noticeForm 与旧版 noticeController.NoticeForm 一致：图片字段为 interface{}，非字符串时断言 panic（旧版行为）。
type noticeForm struct {
	ID      int         `json:"id"`
	Title   string      `json:"title"`
	Img1    interface{} `json:"img1"`
	Img2    interface{} `json:"img2"`
	Img3    interface{} `json:"img3"`
	Content string      `json:"content"`
}

// noticeDTO 复刻旧版 models.Notice 的 JSON 字段名与顺序。
type noticeDTO struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	PublishTime time.Time `json:"publish_time"`
	Img1        string    `json:"img1"`
	Img2        string    `json:"img2"`
	Img3        string    `json:"img3"`
	Publisher   string    `json:"publisher"`
	Content     string    `json:"content"`
}

// noticePublisher 与旧版 getPublisher 一致：未登录时写入未登录错误并返回 nil（调用方随后解引用会 panic）。
func noticePublisher(c *gin.Context, users user.Service, svc notice.Service) *string {
	u, err := currentUser(c, users)
	if err != nil {
		apiException.AbortWithException(c, apiException.NotLogin, err)
		return nil
	}
	p := svc.PublisherOf(u.Username, u.Type)
	return &p
} // 当前用户的发布者名称

// noticeWriteError 把更新、删除的错误映射回旧版：非发布者为 NotAdmin，其余为系统异常。
func noticeWriteError(c *gin.Context, err error) {
	if errors.Is(err, notice.ErrNotPublisher) {
		apiException.AbortWithException(c, apiException.NotAdmin, nil)
		return
	}
	apiException.AbortWithException(c, apiException.ServerError, err)
} // 映射通知写入错误

// InsertNotice 适配 POST /api/foru/information。
//
//	@Summary		发布通知
//	@Description	图片字段不是字符串时旧版 panic，返回 HTTP 500 且正文为空。成功时 data 为 null。
//	@Tags			foru
//	@Accept			json
//	@Produce		json
//	@Param			body	body		noticeForm	true	"通知"
//	@Success		200		{object}	Envelope
//	@Failure		500		{string}	string	"旧版 panic：HTTP 500，正文为空"
//	@x-error-codes	[200404,200500,200501,200502,200503]
//	@x-auth			"foru"
//	@x-init-state	"initialized"
//	@Router			/foru/information [post]
func InsertNotice(svc notice.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm noticeForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		publisher := *noticePublisher(c, users, svc)
		var img1, img2, img3 string
		if postForm.Img1 != nil {
			img1 = postForm.Img1.(string)
		}
		if postForm.Img2 != nil {
			img2 = postForm.Img2.(string)
		}
		if postForm.Img3 != nil {
			img3 = postForm.Img3.(string)
		}
		if err := svc.Create(c, publisher, postForm.Title, postForm.Content, img1, img2, img3); err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 发布通知
} // 适配旧版发布通知

// UpdateNotice 适配 PUT /api/foru/information。
//
//	@Summary		修改通知
//	@Description	只能修改本发布者的通知（否则 200502）；不修改图片。成功时 data 为 null。
//	@Tags			foru
//	@Accept			json
//	@Produce		json
//	@Param			body	body		noticeForm	true	"通知"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200502,200503]
//	@x-auth			"foru"
//	@x-init-state	"initialized"
//	@Router			/foru/information [put]
func UpdateNotice(svc notice.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm noticeForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		publisher := noticePublisher(c, users, svc)
		if err := svc.Update(c, publisher, postForm.ID, postForm.Title, postForm.Content); err != nil {
			noticeWriteError(c, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 更新通知
} // 适配旧版更新通知

// DeleteNotice 适配 DELETE /api/foru/information?notice_id=。
//
//	@Summary		删除通知
//	@Description	只能删除本发布者的通知（否则 200502）。成功时 data 为 null。
//	@Tags			foru
//	@Produce		json
//	@Param			notice_id	query		int	true	"通知 ID"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200502,200503]
//	@x-auth			"foru"
//	@x-init-state	"initialized"
//	@Router			/foru/information [delete]
func DeleteNotice(svc notice.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		noticeID, err := strconv.Atoi(c.Query("notice_id"))
		if err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		publisher := noticePublisher(c, users, svc)
		if err := svc.Delete(c, publisher, noticeID); err != nil {
			noticeWriteError(c, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 删除通知
} // 适配旧版删除通知

// GetNoticeByAdmin 适配 GET /api/foru/information。
//
//	@Summary		管理端通知列表
//	@Description	管理员看到全部通知，其他账号只看到本发布者的通知。
//	@Tags			foru
//	@Produce		json
//	@Success		200		{object}	NoticeListEnvelope
//	@x-error-codes	[200404,200500,200502,200503]
//	@x-auth			"foru"
//	@x-init-state	"initialized"
//	@Router			/foru/information [get]
func GetNoticeByAdmin(svc notice.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		publisher := *noticePublisher(c, users, svc)
		list, err := svc.ListForAdmin(c, publisher)
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, toNoticeDTOs(list))
	} // 管理端通知列表
} // 适配旧版管理端通知列表

// GetNotice 适配 GET /api/func/information。
//
//	@Summary		查询通知列表
//	@Description	返回全部通知；没有通知时 data 为 null。
//	@Tags			notice
//	@Produce		json
//	@Success		200		{object}	NoticeListEnvelope
//	@x-error-codes	[200404,200500,200503]
//	@x-auth			"login"
//	@x-init-state	"initialized"
//	@Router			/func/information [get]
func GetNotice(svc notice.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		list, err := svc.ListAll(c)
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, toNoticeDTOs(list))
	} // 全部通知
} // 适配旧版通知列表

// toNoticeDTOs 保持 nil 与空切片的区别（null 与 []）。
func toNoticeDTOs(list []notice.Notice) []noticeDTO {
	if list == nil {
		return nil
	}
	out := make([]noticeDTO, 0, len(list))
	for _, n := range list {
		out = append(out, noticeDTO(n))
	}
	return out
} // 映射为旧版通知 DTO
