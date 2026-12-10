package legacy

import (
	"time"

	"wejh-go/app/apiException"
	"wejh-go/app/application/supplies"
	"wejh-go/app/application/user"
	"wejh-go/app/utils"

	"github.com/gin-gonic/gin"
)

// suppliesIdentity 与旧版 suppliesController.getIdentity 一致：未登录写入未登录错误，
// 非学生事务大厅/管理员写入系统异常，两种情况都返回 nil（调用方随后解引用会 panic）。
func suppliesIdentity(c *gin.Context, users user.Service) *string {
	u, err := currentUser(c, users)
	if err != nil {
		apiException.AbortWithException(c, apiException.NotLogin, err)
		return nil
	}
	identity, err := supplies.IdentityOf(u.Type)
	if err != nil {
		apiException.AbortWithException(c, apiException.ServerError, nil)
		return nil
	}
	return &identity
} // 当前用户的物资管理身份

// 以下请求体与旧版 suppliesController/QA.go 中的定义逐字段一致（含 binding 规则）。
type createQAForm struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
}
type qaListQuery struct {
	Publisher string `form:"publisher" binding:"required"`
}
type updateQAForm struct {
	ID      int    `json:"id" binding:"required"`
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
}
type deleteQAQuery struct {
	ID int `form:"id" binding:"required"`
}

// qaDTO 复刻旧版 models.QA 的 JSON 字段名与顺序。
type qaDTO struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Content     string    `json:"content"`
	PublishTime time.Time `json:"publish_time"`
	Publisher   string    `json:"publisher"`
}

// toQADTOs 保持 nil 与空切片的区别（null 与 []）。
func toQADTOs(list []supplies.QA) []qaDTO {
	if list == nil {
		return nil
	}
	out := make([]qaDTO, 0, len(list))
	for _, q := range list {
		out = append(out, qaDTO(q))
	}
	return out
} // 映射为旧版问答 DTO

// CreateQA 适配 POST /api/stuac/supplies-borrow/qa。
//
//	@Summary		新增问答
//	@Description	成功时 data 为 null。
//	@Tags			stuac
//	@Accept			json
//	@Produce		json
//	@Param			body	body		createQAForm	true	"问答"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200502,200503]
//	@x-auth			"stuac"
//	@x-init-state	"initialized"
//	@Router			/stuac/supplies-borrow/qa [post]
func CreateQA(svc supplies.QAService, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data createQAForm
		if err := c.ShouldBindJSON(&data); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		identity := *suppliesIdentity(c, users)
		if err := svc.Create(c, identity, data.Title, data.Content); err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 发布问答
} // 适配旧版发布问答

// GetQAList 适配 GET /api/func/supplies-borrow/qa?publisher=。
//
//	@Summary		查询正装借用问答
//	@Description	publisher 必填。
//	@Tags			supplies
//	@Produce		json
//	@Param			publisher	query		string	true	"发布者"
//	@Success		200		{object}	QaListEnvelope
//	@x-error-codes	[200404,200500,200501,200503]
//	@x-auth			"login"
//	@x-init-state	"initialized"
//	@Router			/func/supplies-borrow/qa [get]
func GetQAList(svc supplies.QAService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data qaListQuery
		if err := c.ShouldBindQuery(&data); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		list, err := svc.ListByPublisher(c, data.Publisher)
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, toQADTOs(list))
	} // 按发布方查询问答
} // 适配旧版问答列表

// GetQAListByAdmin 适配 GET /api/stuac/supplies-borrow/qa。
//
//	@Summary		管理端问答列表
//	@Description	按当前账号的物资管理身份返回问答。
//	@Tags			stuac
//	@Produce		json
//	@Success		200		{object}	QaListEnvelope
//	@x-error-codes	[200404,200500,200502,200503]
//	@x-auth			"stuac"
//	@x-init-state	"initialized"
//	@Router			/stuac/supplies-borrow/qa [get]
func GetQAListByAdmin(svc supplies.QAService, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		identity := *suppliesIdentity(c, users)
		list, err := svc.ListForAdmin(c, identity)
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, toQADTOs(list))
	} // 管理端问答列表
} // 适配旧版管理端问答列表

// UpdateQA 适配 PUT /api/stuac/supplies-borrow/qa；非发布方与旧版一样返回系统异常。
//
//	@Summary		修改问答
//	@Description	非本发布方的问答返回 200500（旧版行为）。成功时 data 为 null。
//	@Tags			stuac
//	@Accept			json
//	@Produce		json
//	@Param			body	body		updateQAForm	true	"问答"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200502,200503]
//	@x-auth			"stuac"
//	@x-init-state	"initialized"
//	@Router			/stuac/supplies-borrow/qa [put]
func UpdateQA(svc supplies.QAService, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data updateQAForm
		if err := c.ShouldBindJSON(&data); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		identity := suppliesIdentity(c, users)
		if err := svc.Update(c, identity, data.ID, data.Title, data.Content); err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 更新问答
} // 适配旧版更新问答

// DeleteQA 适配 DELETE /api/stuac/supplies-borrow/qa?id=。
//
//	@Summary		删除问答
//	@Description	成功时 data 为 null。
//	@Tags			stuac
//	@Produce		json
//	@Param			id	query		int	true	"问答 ID"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200502,200503]
//	@x-auth			"stuac"
//	@x-init-state	"initialized"
//	@Router			/stuac/supplies-borrow/qa [delete]
func DeleteQA(svc supplies.QAService, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data deleteQAQuery
		if err := c.ShouldBindQuery(&data); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		identity := suppliesIdentity(c, users)
		if err := svc.Delete(c, identity, data.ID); err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 删除问答
} // 适配旧版删除问答

// personalInfoForm 与旧版 PersonalInfoData 一致（含 binding 规则）。
type personalInfoForm struct {
	Name      string `json:"name" binding:"required"`
	Gender    string `json:"gender" binding:"required"`
	College   string `json:"college" binding:"required"`
	Dormitory string `json:"dormitory" binding:"required"`
	Contact   string `json:"contact" binding:"required"`
}

// personalInfoQuery 与旧版 GetPersonalInfoData 一致。
type personalInfoQuery struct {
	StudentID string `form:"student_id" binding:"required"`
}

// personalInfoDTO 复刻旧版 models.PersonalInfo 的 JSON 字段名与顺序。
type personalInfoDTO struct {
	Name      string `json:"name"`
	Gender    string `json:"gender"`
	StudentID string `json:"student_id"`
	College   string `json:"college"`
	Dormitory string `json:"dormitory"`
	Contact   string `json:"contact"`
}

// toPersonalInfoDTO 保持 nil 输出为 null。
func toPersonalInfoDTO(info *supplies.PersonalInfo) *personalInfoDTO {
	if info == nil {
		return nil
	}
	dto := personalInfoDTO(*info)
	return &dto
} // 映射为旧版个人信息 DTO

// GetPersonalInfo 适配 GET /api/func/supplies-borrow/info。
//
//	@Summary		查询个人信息
//	@Description	未填写时 data 为 null。
//	@Tags			supplies
//	@Produce		json
//	@Success		200		{object}	Envelope{data=personalInfoDTO}
//	@x-error-codes	[200404,200500,200503]
//	@x-auth			"login"
//	@x-init-state	"initialized"
//	@Router			/func/supplies-borrow/info [get]
func GetPersonalInfo(svc supplies.PersonalInfoService, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		u, err := currentUser(c, users)
		if err != nil {
			apiException.AbortWithException(c, apiException.NotLogin, err)
			return
		}
		info, err := svc.Get(c, u.StudentID)
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, toPersonalInfoDTO(info))
	} // 查询当前用户个人信息
} // 适配旧版查询个人信息

// SavePersonalInfo 适配 POST /api/func/supplies-borrow/info；先校验请求体，再检查登录。
//
//	@Summary		保存个人信息
//	@Description	先校验请求体再检查登录。成功时 data 为 null。
//	@Tags			supplies
//	@Accept			json
//	@Produce		json
//	@Param			body	body		personalInfoForm	true	"个人信息"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200503]
//	@x-auth			"login"
//	@x-init-state	"initialized"
//	@Router			/func/supplies-borrow/info [post]
func SavePersonalInfo(svc supplies.PersonalInfoService, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data personalInfoForm
		if err := c.ShouldBindJSON(&data); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		u, err := currentUser(c, users)
		if err != nil {
			apiException.AbortWithException(c, apiException.NotLogin, err)
			return
		}
		err = svc.Save(c, supplies.PersonalInfo{Name: data.Name, Gender: data.Gender, StudentID: u.StudentID,
			College: data.College, Dormitory: data.Dormitory, Contact: data.Contact})
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 保存当前用户个人信息
} // 适配旧版保存个人信息

// GetPersonalInfoByAdmin 适配 GET /api/stuac/supplies-borrow/student-info?student_id=。
//
//	@Summary		查询学生个人信息
//	@Description	未填写时 data 为 null。已存联系方式无法解密时旧版 panic，返回 HTTP 500 且正文为空。
//	@Tags			stuac
//	@Produce		json
//	@Param			student_id	query		string	true	"学号"
//	@Success		200		{object}	Envelope{data=personalInfoDTO}
//	@Failure		500		{string}	string	"旧版 panic：HTTP 500，正文为空"
//	@x-error-codes	[200404,200500,200501,200502,200503]
//	@x-auth			"stuac"
//	@x-init-state	"initialized"
//	@Router			/stuac/supplies-borrow/student-info [get]
func GetPersonalInfoByAdmin(svc supplies.PersonalInfoService, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data personalInfoQuery
		if err := c.ShouldBindQuery(&data); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		identity := suppliesIdentity(c, users)
		if *identity != supplies.IdentityStudentAffairs && *identity != supplies.IdentityAdmin {
			apiException.AbortWithException(c, apiException.NotAdmin, nil)
			return
		}
		info, err := svc.Get(c, data.StudentID)
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, toPersonalInfoDTO(info))
	} // 管理端查询学生个人信息
} // 适配旧版管理端查询个人信息
