// Package theme 定义主题与主题权限用例的新应用 API、业务规则与仓储端口。
// 旧版 HTTP 协议由 app/compat/legacy 适配；主题配置与权限数据以 JSON 字符串存储，
// 下列 JSON 类型与旧版 models 逐字段一致，保证存储内容和请求校验不变。
package theme

import (
	"context"
	"errors"
)

// ErrNotFound 表示查询的记录不存在（对应 GORM 的 ErrRecordNotFound）。
var ErrNotFound = errors.New("record not found")

// BarIcon 与旧版 models.BarIcon 一致。
type BarIcon struct {
	HomeIcon             string `json:"home_icon"`
	FunctionIcon         string `json:"function_icon"`
	MyIcon               string `json:"my_icon"`
	SelectedHomeIcon     string `json:"selected_home_icon"`
	SelectedFunctionIcon string `json:"selected_function_icon"`
	SelectedMyIcon       string `json:"selected_my_icon"`
}

// AppListIcon 与旧版 models.AppListIcon 一致。
type AppListIcon struct {
	ClassIcon         string `json:"class_icon"`
	GradeIcon         string `json:"grade_icon"`
	ExamIcon          string `json:"exam_icon"`
	FreeClassroomIcon string `json:"free_classroom_icon"`
	SchoolcardIcon    string `json:"schoolcard_icon"`
	LendIcon          string `json:"lend_icon"`
	ElectricityIcon   string `json:"electricity_icon"`
	SchoolbusIcon     string `json:"schoolbus_icon"`
	ClothIcon         string `json:"cloth_icon"`
}

// BaseColor 与旧版 models.BaseColor 一致。
type BaseColor struct {
	Base500 string `json:"base_500"`
	Base600 string `json:"base_600"`
	Base700 string `json:"base_700"`
}

// Config 与旧版 models.ThemeConfig 一致，是 themes.theme_config 中存储的 JSON。
type Config struct {
	BarIcon            BarIcon     `json:"bar_icon"`
	AppListIcon        AppListIcon `json:"applist_icon"`
	QuickViewIcon      AppListIcon `json:"quickview_icon"`
	BackgroundImg      string      `json:"background_img"`
	BackgroundColor    string      `json:"background_color"`
	BackgroundPosition string      `json:"background_position"`
	BaseColor          BaseColor   `json:"base_color"`
	SelectionImg       string      `json:"selection_img"`
}

// Theme 是一条主题记录；ConfigJSON 为原始存储字符串。
type Theme struct {
	ID         int
	Name       string
	Type       string
	IsDarkMode bool
	ConfigJSON string
}

// FormatTheme 是对外返回的主题（配置已解析）。
type FormatTheme struct {
	ThemeID    int
	Name       string
	IsDarkMode bool
	Config     Config
}

// Permission 是一条主题权限记录。
//
// Q-005 修复（D-049）之前，授权流程依赖与旧版 models.ThemePermission 相同的元素大小来复现切片扩容；
// 修复后不再依赖，字段保持不变。
type Permission struct {
	ID                 int
	StudentID          string
	CurrentThemeID     int
	CurrentThemeDarkID int
	ThemePermission    string
}

// permissionData 与旧版 models.ThemePermissionData 一致，是 theme_permission 中存储的 JSON。
type permissionData struct {
	ThemeIDs []int `json:"theme_id"`
}

// Repository 是主题服务依赖的仓储端口，由 app/repositories/themeRepository 基于 GORM Gen 实现。
// 每个方法对应旧版 themeServices 中的一条 GORM 调用，语义（排序、零值、条件）逐一保持。
type Repository interface {
	// ThemesByIDs 查询 id IN ids 的主题（不排序）。
	ThemesByIDs(ctx context.Context, ids []int) ([]Theme, error)
	InsertTheme(ctx context.Context, t Theme) error
	// UpdateThemeColumns 无论是否零值都写入 name、is_dark_mode、theme_config。
	UpdateThemeColumns(ctx context.Context, id int, name string, isDarkMode bool, configJSON string) error
	// FirstThemeByID 按主键取主题；id 为 0 时不加条件。不存在时返回 ErrNotFound。
	FirstThemeByID(ctx context.Context, id int) (Theme, error)
	AllThemes(ctx context.Context) ([]Theme, error)
	// PermittedThemes 查询 type = 'all'，ids 非空时再 OR id IN ids（不排序）。
	PermittedThemes(ctx context.Context, ids []int) ([]Theme, error)
	// FirstDefaultThemeID 取 type = 'all' 且明暗模式匹配的主键最小的主题 id；不存在时返回 ErrNotFound。
	FirstDefaultThemeID(ctx context.Context, isDarkMode bool) (int, error)
	DeleteThemeByID(ctx context.Context, id int) error

	// FirstPermission 取该学号主键最小的权限记录；不存在时返回 ErrNotFound。
	FirstPermission(ctx context.Context, studentID string) (Permission, error)
	// InsertPermission 插入权限记录并回填主键。
	InsertPermission(ctx context.Context, p *Permission) error
	PermissionsByStudentIDs(ctx context.Context, studentIDs []string) ([]Permission, error)
	AllPermissions(ctx context.Context) ([]Permission, error)
	// SavePermissions 以 INSERT ... ON DUPLICATE KEY UPDATE 写入全部记录（旧版切片 Save）。
	SavePermissions(ctx context.Context, ps []Permission) error
	// UpdateCurrentThemes 更新该学号全部记录的当前主题，零值字段不写入。
	UpdateCurrentThemes(ctx context.Context, studentID string, id, darkID int) error
	// ReassignCurrentTheme 把当前浅色（或深色）主题为 from 的记录改为 to。
	ReassignCurrentTheme(ctx context.Context, isDarkMode bool, from, to int) error
	UpdatePermissionJSON(ctx context.Context, studentID, permissionJSON string) error

	// Transaction 在同一事务连接上执行 fn，fn 返回错误时回滚。
	Transaction(ctx context.Context, fn func(tx Repository) error) error
}

// Students 是授权时校验学号所需的用户模块端口（users 表归用户模块所有）。
type Students interface {
	// ExistingStudentIDs 返回存在的学号（不排序，可能重复）。
	ExistingStudentIDs(ctx context.Context, studentIDs []string) ([]string, error)
}

// Service 是主题与主题权限的新应用 API；所有错误在旧版协议中都映射为系统异常。
type Service interface {
	Create(ctx context.Context, name, themeType string, isDarkMode bool, cfg Config) error
	Update(ctx context.Context, id int, name string, isDarkMode bool, cfg Config) error
	// ListAll 返回全部主题；没有主题时返回 nil（旧版输出 null）。
	ListAll(ctx context.Context) ([]FormatTheme, error)
	// Delete 校验存在后在事务中删除主题、回退当前主题并改写权限列表。
	Delete(ctx context.Context, id int) error
	// Grant 为学号授予限定主题，返回不存在的学号（all 类型主题直接返回 nil）。
	Grant(ctx context.Context, themeID int, studentIDs []string) ([]string, error)
	// PermittedNames 返回学号可用的主题名称（必要时创建默认权限记录）。
	PermittedNames(ctx context.Context, studentID string) ([]string, error)
	// UserThemes 返回学号可用的主题与当前选择（必要时创建默认权限记录）。
	UserThemes(ctx context.Context, studentID string) (UserThemes, error)
	// Choose 校验主题存在且已授权后更新当前浅色与深色主题。
	Choose(ctx context.Context, studentID string, id, darkID int) error
	// EnsureDefault 确保学号有默认权限记录（旧版 AddDefaultThemePermission，注册时调用）。
	EnsureDefault(ctx context.Context, studentID string) error
}

// UserThemes 是用户可用主题列表与当前选择。
type UserThemes struct {
	Themes             []FormatTheme
	CurrentThemeID     int
	CurrentThemeDarkID int
}
