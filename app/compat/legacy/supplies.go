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
