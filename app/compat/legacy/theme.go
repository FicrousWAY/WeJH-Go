package legacy

import (
	"wejh-go/app/apiException"
	"wejh-go/app/application/theme"
	"wejh-go/app/application/user"
	"wejh-go/app/utils"

	"github.com/gin-gonic/gin"
)

// 以下请求体与旧版 adminController/themeController 中的定义逐字段一致（含 binding 规则）。
// theme.Config 与旧版 models.ThemeConfig 结构相同，因此校验行为也相同。
type createThemeForm struct {
	ThemeName   string       `json:"theme_name" binding:"required"`
	ThemeType   string       `json:"theme_type" binding:"required"`
	IsDarkMode  bool         `json:"is_dark_mode"`
	ThemeConfig theme.Config `json:"theme_config" binding:"required"`
}
type updateThemeForm struct {
	ThemeID     int          `json:"theme_id" binding:"required"`
	ThemeName   string       `json:"theme_name" binding:"required"`
	IsDarkMode  bool         `json:"is_dark_mode"`
	ThemeConfig theme.Config `json:"theme_config" binding:"required"`
}
type deleteThemeQuery struct {
	ID int `form:"id" binding:"required"`
}
type addThemePermissionForm struct {
	ThemeID   int      `json:"theme_id" binding:"required"`
	StudentID []string `json:"student_id" binding:"required"`
}
type getThemePermissionQuery struct {
	StudentID string `form:"student_id" binding:"required"`
}
type chooseThemeForm struct {
	ID     int `json:"id"`
	DarkID int `json:"dark_id"`
}

// formatThemeDTO 复刻旧版 models.FormatTheme 的 JSON 字段名与顺序。
type formatThemeDTO struct {
	ThemeID     int          `json:"theme_id"`
	Name        string       `json:"name"`
	IsDarkMode  bool         `json:"is_dark_mode"`
	ThemeConfig theme.Config `json:"theme_config"`
}

// CreateTheme 适配 POST /api/admin/theme/create。
func CreateTheme(svc theme.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data createThemeForm
		if err := c.ShouldBindJSON(&data); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		if err := svc.Create(c, data.ThemeName, data.ThemeType, data.IsDarkMode, data.ThemeConfig); err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 校验并创建主题
} // 适配旧版创建主题

// UpdateTheme 适配 PUT /api/admin/theme/update。
func UpdateTheme(svc theme.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data updateThemeForm
		if err := c.ShouldBindJSON(&data); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		if err := svc.Update(c, data.ThemeID, data.ThemeName, data.IsDarkMode, data.ThemeConfig); err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 校验并更新主题
} // 适配旧版更新主题

// GetAllTheme 适配 GET /api/admin/theme/get；没有主题时 theme_list 为 null。
func GetAllTheme(svc theme.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		themes, err := svc.ListAll(c)
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, gin.H{"theme_list": toFormatThemeDTOs(themes)})
	} // 查询全部主题
} // 适配旧版主题列表

// DeleteTheme 适配 DELETE /api/admin/theme/delete?id=。
func DeleteTheme(svc theme.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data deleteThemeQuery
		if err := c.ShouldBindQuery(&data); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		if err := svc.Delete(c, data.ID); err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 校验并删除主题
} // 适配旧版删除主题

// AddThemePermission 适配 POST /api/admin/theme/permission/create。
func AddThemePermission(svc theme.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data addThemePermissionForm
		if err := c.ShouldBindJSON(&data); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		invalid, err := svc.Grant(c, data.ThemeID, data.StudentID)
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, gin.H{"invalid_student_ids": invalid})
	} // 授予主题权限
} // 适配旧版添加主题权限

// GetThemePermission 适配 GET /api/admin/theme/permission/get?student_id=。
func GetThemePermission(svc theme.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data getThemePermissionQuery
		if err := c.ShouldBindQuery(&data); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		names, err := svc.PermittedNames(c, data.StudentID)
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, gin.H{"theme_name": names})
	} // 查询学号可用主题名称
} // 适配旧版查询主题权限

// GetThemeList 适配 GET /api/func/theme/get。
func GetThemeList(svc theme.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := currentUser(c, users)
		if err != nil {
			apiException.AbortWithException(c, apiException.NotLogin, err)
			return
		}
		ut, err := svc.UserThemes(c, user.StudentID)
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, gin.H{
			"theme_list":            toFormatThemeDTOs(ut.Themes),
			"current_theme_id":      ut.CurrentThemeID,
			"current_theme_dark_id": ut.CurrentThemeDarkID,
		})
	} // 查询当前用户可用主题
} // 适配旧版用户主题列表

// ChooseCurrentTheme 适配 POST /api/func/theme/choose；先解码请求体，再检查登录。
func ChooseCurrentTheme(svc theme.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data chooseThemeForm
		if err := c.ShouldBindJSON(&data); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		user, err := currentUser(c, users)
		if err != nil {
			apiException.AbortWithException(c, apiException.NotLogin, err)
			return
		}
		if err := svc.Choose(c, user.StudentID, data.ID, data.DarkID); err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 选择当前主题
} // 适配旧版选择主题

// toFormatThemeDTOs 保持 nil 与空切片的区别（null 与 []）。
func toFormatThemeDTOs(list []theme.FormatTheme) []formatThemeDTO {
	if list == nil {
		return nil
	}
	out := make([]formatThemeDTO, 0, len(list))
	for _, t := range list {
		out = append(out, formatThemeDTO{ThemeID: t.ThemeID, Name: t.Name, IsDarkMode: t.IsDarkMode, ThemeConfig: t.Config})
	}
	return out
} // 映射为旧版主题 DTO
