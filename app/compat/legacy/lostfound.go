package legacy

import (
	"errors"
	"math"
	"net/url"
	"strconv"
	"time"

	"wejh-go/app/apiException"
	"wejh-go/app/application/lostfound"
	"wejh-go/app/application/user"
	"wejh-go/app/utils"

	"github.com/gin-gonic/gin"
)

// lostListQuery 与旧版 GetRecordsData 一致。
type lostListQuery struct {
	LostOrFound string `form:"lost_or_found"`
	PageNum     int    `form:"page_num"`
	PageSize    int    `form:"page_size"`
}

// lostForm 与旧版 LostAndFoundForm 一致：图片字段为 interface{}，非字符串时断言 panic（旧版行为）。
type lostForm struct {
	ID               int         `json:"id"`
	Type             bool        `json:"type"`
	Campus           string      `json:"campus"`
	Kind             string      `json:"kind"`
	Img1             interface{} `json:"img1"`
	Img2             interface{} `json:"img2"`
	Img3             interface{} `json:"img3"`
	ItemName         string      `json:"item_name"`
	LostOrFoundPlace string      `json:"lost_or_found_place"`
	LostOrFoundTime  string      `json:"lost_or_found_time"`
	PickupPlace      string      `json:"pickup_place"`
	Contact          string      `json:"contact"`
	Introduction     string      `json:"introduction"`
}

// lostRecordDTO 复刻旧版 models.LostAndFoundRecord 的 JSON（is_processed 不输出）。
type lostRecordDTO struct {
	ID               int       `json:"id"`
	Type             bool      `json:"type"`
	Campus           string    `json:"campus"`
	Kind             string    `json:"kind"`
	PublishTime      time.Time `json:"publish_time"`
	Img1             string    `json:"img1"`
	Img2             string    `json:"img2"`
	Img3             string    `json:"img3"`
	Publisher        string    `json:"publisher"`
	ItemName         string    `json:"item_name"`
	LostOrFoundPlace string    `json:"lost_or_found_place"`
	LostOrFoundTime  string    `json:"lost_or_found_time"`
	PickupPlace      string    `json:"pickup_place"`
	Contact          string    `json:"contact"`
	Introduction     string    `json:"introduction"`
}

// lostKindDTO 复刻旧版 models.LostKind 的 JSON。
type lostKindDTO struct {
	ID       int    `json:"id"`
	KindName string `json:"kind_name"`
}

// lostPublisher 与旧版失物招领 getPublisher 一致：未登录时写入未登录错误并返回 nil。
func lostPublisher(c *gin.Context, users user.Service, svc lostfound.Service) *string {
	u, err := currentUser(c, users)
	if err != nil {
		apiException.AbortWithException(c, apiException.NotLogin, err)
		return nil
	}
	p := svc.PublisherOf(u.Username, u.Type)
	return &p
} // 当前用户的发布者名称

// lostImages 与旧版一致地断言三张图片（nil 视为空字符串）。
func lostImages(f lostForm) (string, string, string) {
	var img1, img2, img3 string
	if f.Img1 != nil {
		img1 = f.Img1.(string)
	}
	if f.Img2 != nil {
		img2 = f.Img2.(string)
	}
	if f.Img3 != nil {
		img3 = f.Img3.(string)
	}
	return img1, img2, img3
} // 取出请求中的图片

// lostPage 输出旧版分页结构；total_page_num 按旧版用 page_size 相除后向上取整。
func lostPage(c *gin.Context, list []lostfound.Record, total int64, pageSize int) {
	var out []lostRecordDTO
	if list != nil {
		out = make([]lostRecordDTO, 0, len(list))
		for _, r := range list {
			out = append(out, lostRecordDTO{ID: r.ID, Type: r.Type, Campus: r.Campus, Kind: r.Kind, PublishTime: r.PublishTime, Img1: r.Img1,
				Img2: r.Img2, Img3: r.Img3, Publisher: r.Publisher, ItemName: r.ItemName, LostOrFoundPlace: r.LostOrFoundPlace,
				LostOrFoundTime: r.LostOrFoundTime, PickupPlace: r.PickupPlace, Contact: r.Contact, Introduction: r.Introduction})
		}
	}
	utils.JsonSuccessResponse(c, gin.H{
		"data":           out,
		"total_page_num": math.Ceil(float64(total) / float64(pageSize)),
	})
} // 输出分页列表

// lostWriteError 把写入错误映射回旧版：非发布者为 NotAdmin，其余为系统异常。
func lostWriteError(c *gin.Context, err error) {
	if errors.Is(err, lostfound.ErrNotPublisher) {
		apiException.AbortWithException(c, apiException.NotAdmin, nil)
		return
	}
	apiException.AbortWithException(c, apiException.ServerError, err)
} // 映射失物招领写入错误

// GetLostRecords 适配 GET /api/func/lost；campus 与 kind 在框架解码后再做一次 QueryUnescape（旧版行为）。
func GetLostRecords(svc lostfound.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		campus, _ := url.QueryUnescape(c.Query("campus"))
		kind, _ := url.QueryUnescape(c.Query("kind"))
		var data lostListQuery
		if err := c.ShouldBindQuery(&data); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		list, total, err := svc.PublicList(c, campus, kind, data.LostOrFound, data.PageNum, data.PageSize)
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		lostPage(c, list, total, data.PageSize)
	} // 公开失物招领列表
} // 适配旧版失物招领列表

// GetLostRecordsByAdmin 适配 GET /api/foru/lost。
func GetLostRecordsByAdmin(svc lostfound.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data lostListQuery
		if err := c.ShouldBindQuery(&data); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		publisher := *lostPublisher(c, users, svc)
		list, total, err := svc.AdminList(c, publisher, data.LostOrFound, data.PageNum, data.PageSize)
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		lostPage(c, list, total, data.PageSize)
	} // 管理端失物招领列表
} // 适配旧版管理端失物招领列表

// GetLostKindList 适配 GET /api/func/lost/kind_list。
func GetLostKindList(svc lostfound.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		kinds, err := svc.Kinds(c)
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		var out []lostKindDTO
		if kinds != nil {
			out = make([]lostKindDTO, 0, len(kinds))
			for _, k := range kinds {
				out = append(out, lostKindDTO(k))
			}
		}
		utils.JsonSuccessResponse(c, out)
	} // 失物类别列表
} // 适配旧版失物类别列表

// InsertLostRecord 适配 POST /api/foru/lost。
func InsertLostRecord(svc lostfound.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm lostForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		publisher := *lostPublisher(c, users, svc)
		img1, img2, img3 := lostImages(postForm)
		err := svc.Create(c, publisher, lostfound.Record{Type: postForm.Type, Campus: postForm.Campus, Kind: postForm.Kind,
			Img1: img1, Img2: img2, Img3: img3, ItemName: postForm.ItemName, LostOrFoundPlace: postForm.LostOrFoundPlace,
			LostOrFoundTime: postForm.LostOrFoundTime, PickupPlace: postForm.PickupPlace, Contact: postForm.Contact, Introduction: postForm.Introduction})
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 发布失物招领
} // 适配旧版发布失物招领

// UpdateLostRecord 适配 PUT /api/foru/lost；图片在校验发布者之后才断言（旧版顺序）。
func UpdateLostRecord(svc lostfound.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm lostForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		publisher := lostPublisher(c, users, svc)
		old, err := svc.Authorize(c, publisher, postForm.ID)
		if err != nil {
			lostWriteError(c, err)
			return
		}
		img1, img2, img3 := lostImages(postForm)
		err = svc.Update(c, old, postForm.ID, lostfound.Record{Campus: postForm.Campus, Kind: postForm.Kind, Img1: img1, Img2: img2, Img3: img3,
			ItemName: postForm.ItemName, LostOrFoundPlace: postForm.LostOrFoundPlace, LostOrFoundTime: postForm.LostOrFoundTime,
			PickupPlace: postForm.PickupPlace, Contact: postForm.Contact, Introduction: postForm.Introduction})
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 更新失物招领
} // 适配旧版更新失物招领

// DeleteLostRecord 适配 DELETE /api/foru/lost?lost_id=。
func DeleteLostRecord(svc lostfound.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		lostID, err := strconv.Atoi(c.Query("lost_id"))
		if err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		publisher := lostPublisher(c, users, svc)
		if err := svc.Delete(c, publisher, lostID); err != nil {
			lostWriteError(c, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 标记失物招领已处理
} // 适配旧版删除失物招领
