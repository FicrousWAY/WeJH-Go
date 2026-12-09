package legacy

import (
	"errors"
	"strconv"

	"wejh-go/app/apiException"
	"wejh-go/app/application/supplies"
	"wejh-go/app/application/user"
	"wejh-go/app/utils"

	"github.com/gin-gonic/gin"
)

// 以下请求体与旧版 suppliesController/supplies.go 中的定义逐字段一致（Specs 元素不做 dive 校验）。
type supplyCampusQuery struct {
	Campus uint8 `form:"campus" binding:"required"`
}
type specInfoForm struct {
	ID    int    `json:"id"`
	Spec  string `json:"spec" binding:"required"`
	Stock uint   `json:"stock" binding:"required"`
}
type suppliesForm struct {
	Name   string         `json:"name" binding:"required"`
	Campus uint8          `json:"campus" binding:"required"`
	Img    interface{}    `json:"img" binding:"required"`
	Specs  []specInfoForm `json:"specs" binding:"required"`
}

// specInputs 把请求中的规格映射为应用层输入。
func specInputs(specs []specInfoForm) []supplies.SpecInput {
	out := make([]supplies.SpecInput, 0, len(specs))
	for _, s := range specs {
		out = append(out, supplies.SpecInput{ID: s.ID, Spec: s.Spec, Stock: s.Stock})
	}
	return out
} // 映射规格输入

// groupSupplies 复刻旧版按名称分组的响应：外层顺序由 map 遍历决定（不确定），组内保持查询顺序，图片与校区取组内第一条。
func groupSupplies(list []supplies.Supply, admin bool) []map[string]interface{} {
	grouped := make(map[string][]supplies.Supply)
	for _, s := range list {
		grouped[s.Name] = append(grouped[s.Name], s)
	}
	var response []map[string]interface{}
	for name, group := range grouped {
		specs := make([]map[string]interface{}, 0)
		img := ""
		var campus uint8
		for i, s := range group {
			spec := map[string]interface{}{"id": s.ID, "spec": s.Spec, "stock": s.Stock}
			if admin {
				spec["borrowed"] = s.Borrowed
			}
			if i == 0 {
				img = s.Img
				campus = s.Campus
			}
			specs = append(specs, spec)
		}
		item := map[string]interface{}{"name": name, "img": img, "specs": specs}
		if admin {
			item["campus"] = campus
		}
		response = append(response, item)
	}
	return response
} // 按名称分组物资

// checkSuppliesAdmin 与旧版一致地解引用身份并校验（身份只可能是两者之一，校验总会通过）。
func checkSuppliesAdmin(c *gin.Context, users user.Service) (string, bool) {
	identity := *suppliesIdentity(c, users)
	if identity != supplies.IdentityStudentAffairs && identity != supplies.IdentityAdmin {
		apiException.AbortWithException(c, apiException.NotAdmin, nil)
		return "", false
	}
	return identity, true
} // 校验物资管理身份

// GetSuppliesList 适配 GET /api/func/supplies-borrow/supplies?campus=。
func GetSuppliesList(svc supplies.SupplyService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data supplyCampusQuery
		if err := c.ShouldBindQuery(&data); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		list, err := svc.ListForUser(c, data.Campus)
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, groupSupplies(list, false))
	} // 用户物资列表
} // 适配旧版物资列表

// GetSuppliesByAdmin 适配 GET /api/stuac/supplies-borrow/supplies?campus=。
func GetSuppliesByAdmin(svc supplies.SupplyService, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data supplyCampusQuery
		if err := c.ShouldBindQuery(&data); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		identity := *suppliesIdentity(c, users)
		list, err := svc.ListForAdmin(c, identity, data.Campus)
		if errors.Is(err, supplies.ErrNotSuppliesAdmin) {
			apiException.AbortWithException(c, apiException.NotAdmin, nil)
			return
		}
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, groupSupplies(list, true))
	} // 管理端物资列表
} // 适配旧版管理端物资列表

// InsertSupplies 适配 POST /api/stuac/supplies-borrow/supplies。
func InsertSupplies(svc supplies.SupplyService, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm suppliesForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		identity, ok := checkSuppliesAdmin(c, users)
		if !ok {
			return
		}
		img := func() string {
			if postForm.Img != nil {
				return postForm.Img.(string)
			}
			return ""
		} // 与旧版一致：非字符串图片 panic
		if err := svc.Insert(c, identity, postForm.Name, postForm.Campus, specInputs(postForm.Specs), img); err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 新增物资
} // 适配旧版新增物资

// UpdateSupplies 适配 PUT /api/stuac/supplies-borrow/supplies。
func UpdateSupplies(svc supplies.SupplyService, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm suppliesForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		identity, ok := checkSuppliesAdmin(c, users)
		if !ok {
			return
		}
		imgRequired := func() string {
			return postForm.Img.(string)
		} // 新建规格时旧版不判空直接断言
		imgOptional := func() string {
			if postForm.Img != nil {
				return postForm.Img.(string)
			}
			return ""
		} // 修改已有规格时旧版先判空
		if err := svc.Update(c, identity, postForm.Name, postForm.Campus, specInputs(postForm.Specs), imgRequired, imgOptional); err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 修改物资
} // 适配旧版修改物资

// DeleteSupplies 适配 DELETE /api/stuac/supplies-borrow/supplies?id=。
func DeleteSupplies(svc supplies.SupplyService, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Query("id"))
		if err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		identity, ok := checkSuppliesAdmin(c, users)
		if !ok {
			return
		}
		if err := svc.Delete(c, identity, id); err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 删除物资
} // 适配旧版删除物资
