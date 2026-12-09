// Package themeRepository 基于 GORM Gen 实现主题与主题权限仓储，生成模型不出本包。
// 每个方法对应旧版 themeServices 中的一条 GORM 调用（注释标明对应关系）。
package themeRepository

import (
	"context"
	"errors"

	"wejh-go/app/application/theme"
	"wejh-go/dao/model"
	"wejh-go/dao/query"

	"gorm.io/gorm"
)

// Repository 是 theme.Repository 的 GORM Gen 实现。
type Repository struct {
	q *query.Query
}

// New 用给定的查询入口创建主题仓储。
func New(q *query.Query) *Repository {
	return &Repository{q: q}
} // 创建主题仓储

var _ theme.Repository = (*Repository)(nil)

// notFound 把 GORM 的记录不存在映射为 theme.ErrNotFound。
func notFound(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return theme.ErrNotFound
	}
	return err
} // 映射未找到错误

func toTheme(m *model.Theme) theme.Theme {
	return theme.Theme{ID: int(m.ID), Name: m.Name, Type: m.Type, IsDarkMode: m.IsDarkMode, ConfigJSON: m.ThemeConfig}
} // 生成模型映射为应用层主题

func toThemes(rows []*model.Theme) []theme.Theme {
	out := make([]theme.Theme, 0, len(rows))
	for _, m := range rows {
		out = append(out, toTheme(m))
	}
	return out
} // 批量映射主题

func toPermission(m *model.ThemePermission) theme.Permission {
	return theme.Permission{ID: int(m.ID), StudentID: m.StudentID, CurrentThemeID: int(m.CurrentThemeID),
		CurrentThemeDarkID: int(m.CurrentThemeDarkID), ThemePermission: m.ThemePermission}
} // 生成模型映射为应用层权限

func toPermissions(rows []*model.ThemePermission) []theme.Permission {
	out := make([]theme.Permission, 0, len(rows))
	for _, m := range rows {
		out = append(out, toPermission(m))
	}
	return out
} // 批量映射权限

func int64s(ids []int) []int64 {
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		out = append(out, int64(id))
	}
	return out
} // 转换主键类型

// ThemesByIDs 对应 Model(&Theme{}).Where("id IN ?", ids).Find。
func (r *Repository) ThemesByIDs(ctx context.Context, ids []int) ([]theme.Theme, error) {
	t := r.q.Theme
	rows, err := t.WithContext(ctx).Where(t.ID.In(int64s(ids)...)).Find()
	if err != nil {
		return nil, err
	}
	return toThemes(rows), nil
} // 按主键列表查询主题

// InsertTheme 对应 Create(&Theme{...})。
func (r *Repository) InsertTheme(ctx context.Context, th theme.Theme) error {
	return r.q.Theme.WithContext(ctx).Create(&model.Theme{Name: th.Name, Type: th.Type, IsDarkMode: th.IsDarkMode, ThemeConfig: th.ConfigJSON})
} // 插入主题

// UpdateThemeColumns 对应 Where("id = ?").Select("name","is_dark_mode","theme_config").Updates(&Theme{...})。
func (r *Repository) UpdateThemeColumns(ctx context.Context, id int, name string, isDarkMode bool, configJSON string) error {
	t := r.q.Theme
	_, err := t.WithContext(ctx).Where(t.ID.Eq(int64(id))).Select(t.Name, t.IsDarkMode, t.ThemeConfig).
		Updates(&model.Theme{Name: name, IsDarkMode: isDarkMode, ThemeConfig: configJSON})
	return err
} // 写入三列（含零值）

// FirstThemeByID 对应 Where(&Theme{ID: id}).First。
func (r *Repository) FirstThemeByID(ctx context.Context, id int) (theme.Theme, error) {
	t := r.q.Theme
	do := t.WithContext(ctx)
	if id != 0 {
		do = do.Where(t.ID.Eq(int64(id)))
	}
	m, err := do.First()
	if err != nil {
		return theme.Theme{}, notFound(err)
	}
	return toTheme(m), nil
} // 按主键取主题

// AllThemes 对应 Model(Theme{}).Find。
func (r *Repository) AllThemes(ctx context.Context) ([]theme.Theme, error) {
	rows, err := r.q.Theme.WithContext(ctx).Find()
	if err != nil {
		return nil, err
	}
	return toThemes(rows), nil
} // 查询全部主题

// PermittedThemes 对应 Where("type = ?", "all")[.Or("id IN ?", ids)].Find。
func (r *Repository) PermittedThemes(ctx context.Context, ids []int) ([]theme.Theme, error) {
	t := r.q.Theme
	do := t.WithContext(ctx).Where(t.Type.Eq("all"))
	if len(ids) > 0 {
		do = do.Or(t.ID.In(int64s(ids)...))
	}
	rows, err := do.Find()
	if err != nil {
		return nil, err
	}
	return toThemes(rows), nil
} // 查询可用主题

// FirstDefaultThemeID 对应 Model(Theme{}).Select("id").Where("type = ? AND is_dark_mode = ?", "all", dark).First(&id)。
func (r *Repository) FirstDefaultThemeID(ctx context.Context, isDarkMode bool) (int, error) {
	t := r.q.Theme
	m, err := t.WithContext(ctx).Select(t.ID).Where(t.Type.Eq("all"), t.IsDarkMode.Is(isDarkMode)).First()
	if err != nil {
		return 0, notFound(err)
	}
	return int(m.ID), nil
} // 取默认主题 id

// DeleteThemeByID 对应 Delete(&Theme{}, id)。
func (r *Repository) DeleteThemeByID(ctx context.Context, id int) error {
	t := r.q.Theme
	_, err := t.WithContext(ctx).Where(t.ID.Eq(int64(id))).Delete()
	return err
} // 按主键删除主题

// FirstPermission 对应 Where("student_id = ?", sid).First。
func (r *Repository) FirstPermission(ctx context.Context, studentID string) (theme.Permission, error) {
	p := r.q.ThemePermission
	m, err := p.WithContext(ctx).Where(p.StudentID.Eq(studentID)).First()
	if err != nil {
		return theme.Permission{}, notFound(err)
	}
	return toPermission(m), nil
} // 取学号的第一条权限记录

// InsertPermission 对应 Create(&newPermission)，并回填主键。
func (r *Repository) InsertPermission(ctx context.Context, perm *theme.Permission) error {
	m := &model.ThemePermission{StudentID: perm.StudentID, CurrentThemeID: int64(perm.CurrentThemeID),
		CurrentThemeDarkID: int64(perm.CurrentThemeDarkID), ThemePermission: perm.ThemePermission}
	err := r.q.ThemePermission.WithContext(ctx).Create(m)
	perm.ID = int(m.ID)
	return err
} // 插入权限记录

// PermissionsByStudentIDs 对应 Where("student_id IN ?", ids).Find。
func (r *Repository) PermissionsByStudentIDs(ctx context.Context, studentIDs []string) ([]theme.Permission, error) {
	p := r.q.ThemePermission
	rows, err := p.WithContext(ctx).Where(p.StudentID.In(studentIDs...)).Find()
	if err != nil {
		return nil, err
	}
	return toPermissions(rows), nil
} // 按学号列表查询权限

// AllPermissions 对应 Model(ThemePermission{}).Find。
func (r *Repository) AllPermissions(ctx context.Context) ([]theme.Permission, error) {
	rows, err := r.q.ThemePermission.WithContext(ctx).Find()
	if err != nil {
		return nil, err
	}
	return toPermissions(rows), nil
} // 查询全部权限

// SavePermissions 对应 Save(&permissions)：切片 Save 即 ON DUPLICATE KEY UPDATE 全部列。
func (r *Repository) SavePermissions(ctx context.Context, ps []theme.Permission) error {
	values := make([]*model.ThemePermission, 0, len(ps))
	for _, perm := range ps {
		values = append(values, &model.ThemePermission{ID: int64(perm.ID), StudentID: perm.StudentID, CurrentThemeID: int64(perm.CurrentThemeID),
			CurrentThemeDarkID: int64(perm.CurrentThemeDarkID), ThemePermission: perm.ThemePermission})
	}
	return r.q.ThemePermission.WithContext(ctx).Save(values...)
} // 批量写回权限

// UpdateCurrentThemes 对应 Where("student_id = ?").Updates(ThemePermission{CurrentThemeID, CurrentThemeDarkID})。
func (r *Repository) UpdateCurrentThemes(ctx context.Context, studentID string, id, darkID int) error {
	p := r.q.ThemePermission
	_, err := p.WithContext(ctx).Where(p.StudentID.Eq(studentID)).
		Updates(&model.ThemePermission{CurrentThemeID: int64(id), CurrentThemeDarkID: int64(darkID)}) // 跳过零值字段
	return err
} // 更新当前主题

// ReassignCurrentTheme 对应 Where(field+" = ?", from).Update(field, to)。
func (r *Repository) ReassignCurrentTheme(ctx context.Context, isDarkMode bool, from, to int) error {
	p := r.q.ThemePermission
	f := p.CurrentThemeID
	if isDarkMode {
		f = p.CurrentThemeDarkID
	}
	_, err := p.WithContext(ctx).Where(f.Eq(int64(from))).Update(f, int64(to))
	return err
} // 回退被删除的当前主题

// UpdatePermissionJSON 对应 Where("student_id = ?").Update("theme_permission", json)。
func (r *Repository) UpdatePermissionJSON(ctx context.Context, studentID, permissionJSON string) error {
	p := r.q.ThemePermission
	_, err := p.WithContext(ctx).Where(p.StudentID.Eq(studentID)).Update(p.ThemePermission, permissionJSON)
	return err
} // 改写权限列表

// ExistingStudentIDs 对应 Select("student_id").Where("student_id IN ?", ids).Find(&users)。
func (r *Repository) ExistingStudentIDs(ctx context.Context, studentIDs []string) ([]string, error) {
	u := r.q.User
	rows, err := u.WithContext(ctx).Select(u.StudentID).Where(u.StudentID.In(studentIDs...)).Find()
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(rows))
	for _, m := range rows {
		out = append(out, m.StudentID)
	}
	return out, nil
} // 查询存在的学号

// Transaction 对应 DB.Transaction：fn 中的仓储使用同一事务连接。
func (r *Repository) Transaction(ctx context.Context, fn func(tx theme.Repository) error) error {
	return r.q.Transaction(func(tx *query.Query) error {
		return fn(&Repository{q: tx})
	}) // 在事务查询入口上执行回调
} // 在事务中执行
