// Package userRepository 基于 GORM Gen 实现用户仓储，生成模型不出本包。
package userRepository

import (
	"context"
	"errors"

	"wejh-go/app/application/user"
	"wejh-go/dao/model"
	"wejh-go/dao/query"

	"gorm.io/gen/field"
	"gorm.io/gorm"
)

// Repository 是 user.Repository 的 GORM Gen 实现。
type Repository struct {
	q *query.Query
}

// New 用给定的查询入口创建用户仓储。
func New(q *query.Query) *Repository {
	return &Repository{q: q}
} // 创建用户仓储

var _ user.Repository = (*Repository)(nil)

// FirstByID 对应 Where(&User{ID: id}).First。
func (r *Repository) FirstByID(ctx context.Context, id int) (user.User, error) {
	u := r.q.User
	do := u.WithContext(ctx)
	if id != 0 {
		do = do.Where(u.ID.Eq(int64(id)))
	}
	return first(do.First())
} // 按主键取用户

// FirstByUsername 对应 Where(&User{Username: username}).First。
func (r *Repository) FirstByUsername(ctx context.Context, username string) (user.User, error) {
	u := r.q.User
	do := u.WithContext(ctx)
	if username != "" {
		do = do.Where(u.Username.Eq(username))
	}
	return first(do.First())
} // 按用户名取用户

// FirstByWechatOpenID 对应 Where(&User{WechatOpenID: openID}).First。
func (r *Repository) FirstByWechatOpenID(ctx context.Context, openID string) (user.User, error) {
	u := r.q.User
	do := u.WithContext(ctx)
	if openID != "" {
		do = do.Where(u.WechatOpenID.Eq(openID))
	}
	return first(do.First())
} // 按 openID 取用户

// FirstByStudentIDExact 对应 Model(User{}).Where("student_id = ?", sid).First。
func (r *Repository) FirstByStudentIDExact(ctx context.Context, studentID string) (user.User, error) {
	u := r.q.User
	return first(u.WithContext(ctx).Where(u.StudentID.Eq(studentID)).First())
} // 按学号精确取用户

// Insert 对应 Create(&user)，回填主键。
func (r *Repository) Insert(ctx context.Context, usr *user.User) error {
	m := toModel(*usr)
	err := r.q.User.WithContext(ctx).Create(&m)
	usr.ID = int(m.ID)
	return err
} // 插入用户

// SaveAllColumns 对应旧版 Save(user)：UPDATE 全部非主键列；RowsAffected 为 0 时与 GORM Save 一样改为 upsert。
func (r *Repository) SaveAllColumns(ctx context.Context, usr user.User) error {
	u := r.q.User
	m := toModel(usr)
	m.ID = 0
	info, err := u.WithContext(ctx).Where(u.ID.Eq(int64(usr.ID))).
		Select(u.Username, u.Type, u.StudentID, u.JhPassword, u.WechatOpenID, u.UnionID, u.LibPassword, u.ZfPassword,
			u.DeviceID, u.PhoneNum, u.YxyUID, u.OauthPassword, u.CreateTime, u.ThemePreference).
		Updates(&m)
	if err != nil || info.RowsAffected != 0 {
		return err
	}
	m.ID = int64(usr.ID)
	return u.WithContext(ctx).Save(&m)
} // 写回全部列

// UpdateNonZero 对应 Model(User{}).Where(User{Username, ID}).Updates(user)。
func (r *Repository) UpdateNonZero(ctx context.Context, usr user.User) error {
	u := r.q.User
	do := u.WithContext(ctx)
	if usr.Username != "" {
		do = do.Where(u.Username.Eq(usr.Username))
	}
	if usr.ID != 0 {
		do = do.Where(u.ID.Eq(int64(usr.ID)))
	}
	m := toModel(usr)
	m.ID = 0 // 主键只作条件（旧版同时 SET id = 原值，结果相同）
	_, err := do.Updates(&m)
	return err
} // 写回非零值字段

// DeleteByID 对应 Delete(user)（按主键）。
func (r *Repository) DeleteByID(ctx context.Context, id int) error {
	u := r.q.User
	do := u.WithContext(ctx)
	if id != 0 {
		do = do.Where(u.ID.Eq(int64(id)))
	}
	_, err := do.Delete()
	return err
} // 按主键删除用户

// UpdateThemePreference 对应 Model(&User{}).Where("id = ?", id).Update("theme_preference", theme)。
func (r *Repository) UpdateThemePreference(ctx context.Context, id int, theme string) error {
	u := r.q.User
	_, err := u.WithContext(ctx).Where(u.ID.Eq(int64(id))).Update(u.ThemePreference, theme)
	return err
} // 更新主题偏好

// ClearYxyDevice 对应 Model(&User{}).Where("id = ?", id).Updates(map{"device_id": "", ["yxy_uid": ""]})。
func (r *Repository) ClearYxyDevice(ctx context.Context, id int, clearUID bool) error {
	u := r.q.User
	columns := []field.AssignExpr{u.DeviceID.Value("")}
	if clearUID {
		columns = append(columns, u.YxyUID.Value(""))
	}
	_, err := u.WithContext(ctx).Where(u.ID.Eq(int64(id))).UpdateSimple(columns...)
	return err
} // 清空易校园设备号

// ExistingStudentIDs 对应 Select("student_id").Where("student_id IN ?", ids).Find(&users)。
func (r *Repository) ExistingStudentIDs(ctx context.Context, studentIDs []string) ([]string, error) {
	u := r.q.User
	var out []string
	err := u.WithContext(ctx).Where(u.StudentID.In(studentIDs...)).Pluck(u.StudentID, &out)
	return out, err
} // 查询存在的学号

// toModel 把应用层用户映射为生成模型；零值时间映射为 nil（旧版零值时间在 Updates 中被跳过）。
func toModel(usr user.User) model.User {
	m := model.User{ID: int64(usr.ID), Username: usr.Username, Type: int64(usr.Type), StudentID: usr.StudentID, JhPassword: usr.JHPassword,
		WechatOpenID: usr.WechatOpenID, UnionID: usr.UnionID, LibPassword: usr.LibPassword, ZfPassword: usr.ZFPassword, DeviceID: usr.DeviceID,
		PhoneNum: usr.PhoneNum, YxyUID: usr.YxyUid, OauthPassword: usr.OauthPassword, ThemePreference: usr.ThemePreference}
	if !usr.CreateTime.IsZero() {
		t := usr.CreateTime
		m.CreateTime = &t
	}
	return m
} // 应用层用户映射为生成模型

// first 把 First 的结果映射为应用层用户与 ErrNotFound。
func first(m *model.User, err error) (user.User, error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return user.User{}, user.ErrNotFound
	}
	if err != nil {
		return user.User{}, err
	}
	return fromModel(m), nil
} // 映射单条查询结果

func fromModel(m *model.User) user.User {
	out := user.User{ID: int(m.ID), Username: m.Username, Type: int(m.Type), StudentID: m.StudentID, JHPassword: m.JhPassword,
		WechatOpenID: m.WechatOpenID, UnionID: m.UnionID, LibPassword: m.LibPassword, ZFPassword: m.ZfPassword, DeviceID: m.DeviceID,
		PhoneNum: m.PhoneNum, YxyUid: m.YxyUID, OauthPassword: m.OauthPassword, ThemePreference: m.ThemePreference}
	if m.CreateTime != nil {
		out.CreateTime = *m.CreateTime
	}
	return out
} // 生成模型映射为应用层用户
