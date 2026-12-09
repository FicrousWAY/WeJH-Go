package theme

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
)

// service 是主题 API 的实现，算法与旧版 themeServices 逐步对应（包括已知缺陷，见 D-016）。
type service struct {
	repo Repository
}

// NewService 创建主题服务。
func NewService(repo Repository) Service {
	return &service{repo: repo}
} // 创建主题服务

func (s *service) Create(ctx context.Context, name, themeType string, isDarkMode bool, cfg Config) error {
	raw, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	return s.repo.InsertTheme(ctx, Theme{Name: name, Type: themeType, IsDarkMode: isDarkMode, ConfigJSON: string(raw)})
} // 创建主题

func (s *service) Update(ctx context.Context, id int, name string, isDarkMode bool, cfg Config) error {
	raw, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	return s.repo.UpdateThemeColumns(ctx, id, name, isDarkMode, string(raw))
} // 更新主题名称、明暗模式与配置

func (s *service) ListAll(ctx context.Context) ([]FormatTheme, error) {
	themes, err := s.repo.AllThemes(ctx)
	if err != nil {
		return nil, err
	}
	return format(themes)
} // 查询并解析全部主题

func (s *service) Delete(ctx context.Context, id int) error {
	if err := s.checkExist(ctx, id); err != nil {
		return err
	}
	t, err := s.repo.FirstThemeByID(ctx, id)
	if err != nil {
		return err
	}
	return s.repo.Transaction(ctx, func(tx Repository) error {
		if err := tx.DeleteThemeByID(ctx, id); err != nil {
			return err
		}
		fallback, err := tx.FirstDefaultThemeID(ctx, t.IsDarkMode)
		if err != nil {
			return err // 没有同模式的默认主题时回滚
		}
		if err := tx.ReassignCurrentTheme(ctx, t.IsDarkMode, id, fallback); err != nil {
			return err
		}
		if t.Type == "all" {
			return nil
		}
		perms, err := tx.AllPermissions(ctx)
		if err != nil {
			return err
		}
		updated := map[string]permissionData{} // 同一学号多条记录时以最后一条为准（旧版行为）
		for _, p := range perms {
			var data permissionData
			if err := json.Unmarshal([]byte(p.ThemePermission), &data); err != nil {
				return err
			}
			kept := removeThemeID(data.ThemeIDs, id)
			if len(kept) != len(data.ThemeIDs) {
				data.ThemeIDs = kept
				if len(kept) == 0 {
					data.ThemeIDs = []int{}
				}
				updated[p.StudentID] = data
			}
		}
		for studentID, data := range updated {
			raw, err := json.Marshal(data)
			if err != nil {
				return err
			}
			if err := tx.UpdatePermissionJSON(ctx, studentID, string(raw)); err != nil {
				return err
			}
		}
		return nil
	}) // 删除主题并修正权限
} // 删除主题

func (s *service) Grant(ctx context.Context, themeID int, reqStudentIDs []string) ([]string, error) {
	if err := s.checkExist(ctx, themeID); err != nil {
		return nil, err
	}
	t, err := s.repo.FirstThemeByID(ctx, themeID)
	if err != nil {
		return nil, err
	}
	if t.Type == "all" {
		return nil, nil
	}
	if len(reqStudentIDs) == 0 {
		return nil, errors.New("reqStudentIDs is invalid")
	}
	existing, err := s.repo.ExistingStudentIDs(ctx, reqStudentIDs)
	if err != nil {
		return nil, err
	}
	exists := map[string]bool{}
	for _, sid := range existing {
		exists[sid] = true
	}
	var studentIDs, invalid []string
	for _, sid := range reqStudentIDs { // 保留请求顺序与重复项
		if exists[sid] {
			studentIDs = append(studentIDs, sid)
		} else {
			invalid = append(invalid, sid)
		}
	}
	if len(studentIDs) == 0 {
		return invalid, nil
	}

	found, err := s.repo.PermissionsByStudentIDs(ctx, studentIDs)
	if err != nil {
		return nil, err
	}
	// 旧版 GORM Find 结果是容量 20 的切片；之后的追加可能扩容，使 permissionMap 中的指针指向旧数组，
	// 这些学号的修改随之丢失。此处按同样方式构造切片以保持旧版结果（Q-005）。
	permissions := make([]Permission, 0, 20)
	for _, p := range found {
		permissions = append(permissions, p)
	}
	permissionMap := map[string]*Permission{}
	for i, p := range permissions {
		permissionMap[p.StudentID] = &permissions[i]
	}
	for _, sid := range studentIDs {
		permission, ok := permissionMap[sid]
		if !ok {
			created, err := s.ensureDefault(ctx, sid)
			if err != nil {
				return nil, err
			}
			permissions = append(permissions, created)
			permission = &permissions[len(permissions)-1]
		}
		var data permissionData
		if err := json.Unmarshal([]byte(permission.ThemePermission), &data); err != nil {
			return nil, err
		}
		if !slices.Contains(data.ThemeIDs, themeID) {
			data.ThemeIDs = append(data.ThemeIDs, themeID)
			raw, err := json.Marshal(data)
			if err != nil {
				return nil, err
			}
			permission.ThemePermission = string(raw)
		}
	}
	if err := s.repo.SavePermissions(ctx, permissions); err != nil {
		return nil, err
	}
	return invalid, nil
} // 为学号授予限定主题

func (s *service) PermittedNames(ctx context.Context, studentID string) ([]string, error) {
	themes, err := s.permitted(ctx, studentID)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, t := range themes {
		names = append(names, t.Name)
	}
	return names, nil
} // 查询可用主题名称

func (s *service) UserThemes(ctx context.Context, studentID string) (UserThemes, error) {
	p, err := s.repo.FirstPermission(ctx, studentID)
	if errors.Is(err, ErrNotFound) {
		p, err = s.ensureDefault(ctx, studentID)
	}
	if err != nil {
		return UserThemes{}, err
	}
	themes, err := s.permitted(ctx, studentID)
	if err != nil {
		return UserThemes{}, err
	}
	list, err := format(themes)
	if err != nil {
		return UserThemes{}, err
	}
	return UserThemes{Themes: list, CurrentThemeID: p.CurrentThemeID, CurrentThemeDarkID: p.CurrentThemeDarkID}, nil
} // 查询可用主题与当前选择

func (s *service) Choose(ctx context.Context, studentID string, id, darkID int) error {
	if err := s.checkExist(ctx, id, darkID); err != nil {
		return err
	}
	themes, err := s.permitted(ctx, studentID)
	if err != nil {
		return err
	}
	var ids []int
	for _, t := range themes {
		ids = append(ids, t.ID)
	}
	if !slices.Contains(ids, id) {
		return errors.New("the light theme ID is not in the user's permission list")
	}
	if !slices.Contains(ids, darkID) {
		return errors.New("the dark theme ID is not in the user's permission list")
	}
	return s.repo.UpdateCurrentThemes(ctx, studentID, id, darkID)
} // 选择当前浅色与深色主题

func (s *service) EnsureDefault(ctx context.Context, studentID string) error {
	_, err := s.ensureDefault(ctx, studentID)
	return err
} // 确保默认权限记录

// checkExist 与旧版 CheckThemeExist 一致：按行数比较，因此重复的 id 会被判为不存在。
func (s *service) checkExist(ctx context.Context, ids ...int) error {
	themes, err := s.repo.ThemesByIDs(ctx, ids)
	if err != nil {
		return err
	}
	if len(themes) != len(ids) {
		return errors.New("some theme not exist")
	}
	return nil
} // 校验主题存在

// ensureDefault 与旧版 AddDefaultThemePermission 一致：已有记录时直接返回，否则以默认浅色/深色主题创建。
func (s *service) ensureDefault(ctx context.Context, studentID string) (Permission, error) {
	existing, err := s.repo.FirstPermission(ctx, studentID)
	if err == nil {
		return existing, nil
	}
	if !errors.Is(err, ErrNotFound) {
		return Permission{}, err
	}
	raw, err := json.Marshal(permissionData{ThemeIDs: []int{}})
	if err != nil {
		return Permission{}, err
	}
	light, err := s.repo.FirstDefaultThemeID(ctx, false)
	if err != nil {
		return Permission{}, err
	}
	dark, err := s.repo.FirstDefaultThemeID(ctx, true)
	if err != nil {
		return Permission{}, err
	}
	p := Permission{StudentID: studentID, CurrentThemeID: light, CurrentThemeDarkID: dark, ThemePermission: string(raw)}
	err = s.repo.InsertPermission(ctx, &p)
	return p, err
} // 确保学号有默认权限记录

// permitted 与旧版 getPermittedThemes 一致。
func (s *service) permitted(ctx context.Context, studentID string) ([]Theme, error) {
	var data permissionData
	p, err := s.repo.FirstPermission(ctx, studentID)
	switch {
	case errors.Is(err, ErrNotFound):
		if _, err := s.ensureDefault(ctx, studentID); err != nil {
			return nil, err
		}
		data = permissionData{ThemeIDs: []int{}}
	case err != nil:
		return nil, err
	default:
		if err := json.Unmarshal([]byte(p.ThemePermission), &data); err != nil {
			return nil, err
		}
	}
	return s.repo.PermittedThemes(ctx, data.ThemeIDs)
} // 查询学号可用的主题

// format 解析主题配置；没有主题时返回 nil（旧版输出 null）。
func format(themes []Theme) ([]FormatTheme, error) {
	var out []FormatTheme
	for _, t := range themes {
		var cfg Config
		if err := json.Unmarshal([]byte(t.ConfigJSON), &cfg); err != nil {
			return nil, err
		}
		out = append(out, FormatTheme{ThemeID: t.ID, Name: t.Name, IsDarkMode: t.IsDarkMode, Config: cfg})
	}
	return out, nil
} // 解析主题配置

// removeThemeID 与旧版一致：没有剩余项时返回 nil。
func removeThemeID(ids []int, id int) []int {
	var kept []int
	for _, v := range ids {
		if v != id {
			kept = append(kept, v)
		}
	}
	return kept
} // 从列表中移除主题 id
