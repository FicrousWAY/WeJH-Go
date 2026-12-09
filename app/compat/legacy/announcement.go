// Package legacy 是旧版 HTTP 协议的兼容层：按旧规则解码请求、调用新应用 API，
// 再把结果与错误映射回旧版 code/msg/data、HTTP 状态和副作用。本包不访问数据库、不含业务规则。
package legacy

import (
	"time"

	"wejh-go/app/apiException"
	"wejh-go/app/application/announcement"
	"wejh-go/app/utils"

	"github.com/gin-gonic/gin"
)

// announcementDTO 复刻旧版 models.Announcement 的 JSON 字段名与顺序。
type announcementDTO struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Content     string    `json:"content"`
	PublishTime time.Time `json:"publishTime"`
}

// 以下请求体与旧版 adminController 中的定义逐字段一致（含 binding 规则）。
type createAnnouncementForm struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content"`
}
type updateAnnouncementForm struct {
	ID      int    `json:"id" binding:"required"`
	Title   string `json:"title" binding:"required"`
	Content string `json:"content"`
}
type deleteAnnouncementForm struct {
	ID int `json:"id" binding:"required"`
}

// legacyAnnouncementLimit 是旧版 systemController.GetAnnouncement 的固定条数。
const legacyAnnouncementLimit = 20

// GetAnnouncement 适配 POST /api/announcement。
func GetAnnouncement(svc announcement.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		list, err := svc.List(c, legacyAnnouncementLimit)
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, toAnnouncementDTOs(list))
	} // 查询公告列表并按旧格式输出
} // 适配旧版公告列表

// CreateAnnouncement 适配 POST /api/admin/announcement/create。
func CreateAnnouncement(svc announcement.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm createAnnouncementForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		if err := svc.Create(c, announcement.CreateCommand{Title: postForm.Title, Content: postForm.Content}); err != nil {
			apiException.AbortWithError(c, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 校验并创建公告
} // 适配旧版创建公告

// UpdateAnnouncement 适配 POST /api/admin/announcement/update；旧版把服务错误映射为参数错误。
func UpdateAnnouncement(svc announcement.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm updateAnnouncementForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		if err := svc.Update(c, announcement.UpdateCommand{ID: postForm.ID, Title: postForm.Title, Content: postForm.Content}); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 校验并更新公告
} // 适配旧版更新公告

// DeleteAnnouncement 适配 POST /api/admin/announcement/delete；旧版把服务错误映射为参数错误。
func DeleteAnnouncement(svc announcement.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm deleteAnnouncementForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		if err := svc.Delete(c, postForm.ID); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 校验并删除公告
} // 适配旧版删除公告

// toAnnouncementDTOs 保持 nil 与空切片的区别（null 与 []）。
func toAnnouncementDTOs(list []announcement.Announcement) []announcementDTO {
	if list == nil {
		return nil
	}
	out := make([]announcementDTO, 0, len(list))
	for _, a := range list {
		out = append(out, announcementDTO{ID: a.ID, Title: a.Title, Content: a.Content, PublishTime: a.PublishTime})
	}
	return out
} // 映射为旧版公告 DTO
