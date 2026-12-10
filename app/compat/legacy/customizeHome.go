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
//
//	@Summary		查询自定义首页
//	@Description	返回当前用户保存的首页项；没有记录时返回 200500（旧版行为）。
//	@Tags			home
//	@Produce		json
//	@Success		200		{object}	Envelope{data=[]string}
//	@x-error-codes	[200404,200500,200503]
//	@x-auth			"login"
//	@x-init-state	"initialized"
//	@Router			/func/home/get [get]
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
//
//	@Summary		更新自定义首页
//	@Description	先解码请求体再检查登录。旧版标签拼写错误，content 实际不校验，缺失时按空列表保存。成功时 data 为 null。
//	@Tags			home
//	@Accept			json
//	@Produce		json
//	@Param			body	body		updateCustomizeHomeForm	true	"首页项"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200503]
//	@x-auth			"login"
//	@x-init-state	"initialized"
//	@Router			/func/home/update [post]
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
