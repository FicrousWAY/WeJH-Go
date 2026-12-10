package legacy

import (
	"wejh-go/app/apiException"
	"wejh-go/app/application/imageupload"
	"wejh-go/app/utils"

	"github.com/gin-gonic/gin"
)

// UploadImg 适配 POST /api/foru/upload_img：与旧版一致，忽略表单解析错误，缺少 img 字段时 panic；
// 先把上传文件保存到 ./tmp，再交给转码服务，成功时返回 webp URL 前缀加文件名。
//
//	@Summary		上传图片
//	@Description	multipart 字段 img。图片转换失败返回 200518。缺少 img 字段时旧版 panic，返回 HTTP 500 且正文为空。data 为图片地址。
//	@Tags			foru
//	@Accept			multipart/form-data
//	@Produce		json
//	@Param			img	formData	file	true	"图片"
//	@Success		200		{object}	Envelope{data=string}
//	@Failure		500		{string}	string	"旧版 panic：HTTP 500，正文为空"
//	@x-error-codes	[200404,200502,200503,200518]
//	@x-auth			"foru"
//	@x-init-state	"initialized"
//	@Router			/foru/upload_img [post]
func UploadImg(svc imageupload.Service, urlPrefix func() string) gin.HandlerFunc {
	return func(c *gin.Context) {
		form, _ := c.MultipartForm()
		img := form.File["img"][0]
		_ = c.SaveUploadedFile(img, "./tmp/"+img.Filename)
		fileName, err := svc.Convert(img.Filename)
		if err != nil {
			apiException.AbortWithException(c, apiException.ImgTypeError, err)
			return
		}
		utils.JsonSuccessResponse(c, urlPrefix()+fileName)
	} // 上传图片
} // 适配旧版上传图片
