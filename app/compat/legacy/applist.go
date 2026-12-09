package legacy

import (
	"wejh-go/app/apiException"
	"wejh-go/app/application/applist"
	"wejh-go/app/utils"

	"github.com/gin-gonic/gin"
)

// appListDTO 复刻旧版 models.AppList 的 JSON 字段名与顺序；旧版更新接口也直接用它解码请求（无 binding 规则）。
type appListDTO struct {
	ID              int64  `json:"id"`
	Title           string `json:"title"`
	Route           string `json:"route"`
	BackgroundColor string `json:"backgroundColor"`
	Icon            string `json:"icon"`
	Require         string `json:"require"`
}

// 以下请求体与旧版 adminController 中的定义逐字段一致（含 binding 规则）。
type createAppListForm struct {
	Title           string `json:"title" binding:"required"`
	Route           string `json:"route" binding:"required"`
	BackgroundColor string `json:"backgroundColor" binding:"required"`
	Icon            string `json:"icon" binding:"required"`
	Require         string `json:"require" binding:"required"`
}
type deleteAppListForm struct {
	ID int64 `json:"id" binding:"required"`
}

// legacyAppListLimit 是旧版 systemController.GetAppList 的固定条数。
const legacyAppListLimit = 10

// GetAppList 适配 POST /api/applist。
func GetAppList(svc applist.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		list, err := svc.List(c, legacyAppListLimit)
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, toAppListDTOs(list))
	} // 查询应用列表并按旧格式输出
} // 适配旧版应用列表

// CreateAppList 适配 POST /api/admin/applist/create；旧版把服务错误映射为系统异常。
func CreateAppList(svc applist.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm createAppListForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		err := svc.Create(c, applist.CreateCommand{
			Title: postForm.Title, Route: postForm.Route, BackgroundColor: postForm.BackgroundColor, Icon: postForm.Icon, Require: postForm.Require,
		})
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 校验并创建应用列表项
} // 适配旧版创建应用列表项

// UpdateAppList 适配 POST /api/admin/applist/update；旧版不校验字段，服务错误映射为系统异常。
func UpdateAppList(svc applist.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm appListDTO
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		if err := svc.Update(c, applist.UpdateCommand(postForm)); err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 更新应用列表项
} // 适配旧版更新应用列表项

// DeleteAppList 适配 POST /api/admin/applist/delete；旧版把服务错误映射为系统异常。
func DeleteAppList(svc applist.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm deleteAppListForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		if err := svc.Delete(c, postForm.ID); err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 校验并删除应用列表项
} // 适配旧版删除应用列表项

// toAppListDTOs 保持 nil 与空切片的区别（null 与 []）。
func toAppListDTOs(list []applist.AppList) []appListDTO {
	if list == nil {
		return nil
	}
	out := make([]appListDTO, 0, len(list))
	for _, a := range list {
		out = append(out, appListDTO(a))
	}
	return out
} // 映射为旧版应用列表 DTO
