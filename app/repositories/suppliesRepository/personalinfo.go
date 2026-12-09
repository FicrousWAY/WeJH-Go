package suppliesRepository

import (
	"context"
	"errors"

	"wejh-go/app/application/supplies"
	"wejh-go/dao/model"

	"gorm.io/gorm"
)

var _ supplies.PersonalInfoRepository = (*Repository)(nil)

// FirstPersonalInfo 对应 Where(&PersonalInfo{StudentID: sid}).First（按主键 student_id 排序取第一条）。
func (r *Repository) FirstPersonalInfo(ctx context.Context, studentID string) (supplies.PersonalInfo, error) {
	t := r.q.PersonalInfo
	do := t.WithContext(ctx)
	if studentID != "" {
		do = do.Where(t.StudentID.Eq(studentID))
	}
	m, err := do.First()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return supplies.PersonalInfo{}, supplies.ErrNotFound
	}
	if err != nil {
		return supplies.PersonalInfo{}, err
	}
	return supplies.PersonalInfo(*m), nil
} // 按学号取个人信息

// SavePersonalInfo 对应旧版 Omit("id").Save(&info)：学号为空时直接 INSERT；否则 UPDATE 全部非主键列，
// RowsAffected 为 0 时与 GORM Save 一样改为 upsert。
func (r *Repository) SavePersonalInfo(ctx context.Context, info supplies.PersonalInfo) error {
	t := r.q.PersonalInfo
	m := model.PersonalInfo(info)
	if info.StudentID == "" {
		return t.WithContext(ctx).Create(&m) // 主键为零值时 GORM Save 直接 INSERT（重复时报错）
	}
	res, err := t.WithContext(ctx).Where(t.StudentID.Eq(info.StudentID)).
		Select(t.Name, t.Gender, t.College, t.Dormitory, t.Contact).
		Updates(&model.PersonalInfo{Name: m.Name, Gender: m.Gender, College: m.College, Dormitory: m.Dormitory, Contact: m.Contact})
	if err != nil || res.RowsAffected != 0 {
		return err
	}
	return t.WithContext(ctx).Save(&m)
} // 创建或覆盖个人信息
