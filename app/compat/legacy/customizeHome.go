package legacy

import (
	"wejh-go/app/apiException"
	"wejh-go/app/application/customizehome"
	"wejh-go/app/application/user"
	"wejh-go/app/utils"

	"github.com/gin-gonic/gin"
)

// updateCustomizeHomeForm 与旧版一致；旧版标签拼写为 binging，因此 content 实际不校验，缺失时按空列表处理。
type updateCustomizeHomeForm struct {
	Content []string `json:"content" binging:"required"`
}

// GetCustomizeHome 适配 GET /api/func/home/get；没有记录时旧版返回系统异常。
func GetCustomizeHome(svc customizehome.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := currentUser(c, users)
		if err != nil {
			apiException.AbortWithException(c, apiException.NotLogin, err)
			return
		}
		homes, err := svc.Get(c, user.Username)
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, homes)
	} // 查询当前用户的首页项
} // 适配旧版查询自定义首页

// UpdateCustomizeHome 适配 POST /api/func/home/update；先校验请求体，再检查登录。
func UpdateCustomizeHome(svc customizehome.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm updateCustomizeHomeForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		user, err := currentUser(c, users)
		if err != nil {
			apiException.AbortWithException(c, apiException.NotLogin, err)
			return
		}
		if err := svc.Save(c, user.Username, postForm.Content); err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 保存当前用户的首页项
} // 适配旧版更新自定义首页
