package suppliesRepository

import (
	"context"
	"errors"
	"time"

	"wejh-go/app/application/supplies"
	"wejh-go/dao/model"

	"gorm.io/gen"
	"gorm.io/gorm"
)

var _ supplies.BorrowRepository = (*Repository)(nil)

func borrowFromModel(m *model.BorrowRecord) supplies.BorrowRecord {
	r := supplies.BorrowRecord{ID: int(m.ID), Name: m.Name, Gender: m.Gender, StudentID: m.StudentID, College: m.College,
		Dormitory: m.Dormitory, Contact: m.Contact, Campus: m.Campus, SuppliesID: int(m.SuppliesID), Count: uint(m.Count),
		Organization: m.Organization, Status: int(m.Status)}
	if m.ApplyTime != nil {
		r.ApplyTime = *m.ApplyTime
	}
	if m.BorrowTime != nil {
		r.BorrowTime = *m.BorrowTime
	}
	if m.ReturnTime != nil {
		r.ReturnTime = *m.ReturnTime
	}
	return r
} // 生成模型映射为借用记录

func borrowsFromModels(rows []*model.BorrowRecord, err error) ([]supplies.BorrowRecord, error) {
	if err != nil {
		return nil, err
	}
	out := make([]supplies.BorrowRecord, 0, len(rows))
	for _, m := range rows {
		out = append(out, borrowFromModel(m))
	}
	return out, nil
} // 批量映射借用记录

// borrowConds 对应旧版 models.BorrowRecord 结构体条件（零值字段跳过）。
func (r *Repository) borrowConds(campus uint8, status int, studentID string, supplyID int) []gen.Condition {
	t := r.q.BorrowRecord
	var conds []gen.Condition
	if studentID != "" {
		conds = append(conds, t.StudentID.Eq(studentID))
	}
	if campus != 0 {
		conds = append(conds, t.Campus.Eq(campus))
	}
	if supplyID != 0 {
		conds = append(conds, t.SuppliesID.Eq(int64(supplyID)))
	}
	if status != 0 {
		conds = append(conds, t.Status.Eq(int64(status)))
	}
	return conds
} // 构造借用记录结构体条件

// UserBorrows 对应旧版 GetBorrowRecord 的两种查询。
func (r *Repository) UserBorrows(ctx context.Context, campus uint8, status int, studentID string) ([]supplies.BorrowRecord, error) {
	t := r.q.BorrowRecord
	do := t.WithContext(ctx)
	if status == 1 {
		return borrowsFromModels(do.Where(r.borrowConds(campus, 1, studentID, 0)...).
			Or(r.borrowConds(campus, 2, studentID, 0)...).Order(t.ApplyTime.Desc()).Find())
	}
	return borrowsFromModels(do.Where(r.borrowConds(campus, status, studentID, 0)...).Order(t.BorrowTime, t.ApplyTime.Desc()).Find())
} // 查询用户借用记录

// FirstSupplyUnscoped 对应 Unscoped().Where(Supplies{ID: id}).First。
func (r *Repository) FirstSupplyUnscoped(ctx context.Context, id int) (supplies.Supply, error) {
	t := r.q.Supply
	do := t.WithContext(ctx).Unscoped()
	if id != 0 {
		do = do.Where(t.ID.Eq(int64(id)))
	}
	m, err := do.First()
	if err != nil {
		return supplies.Supply{}, err
	}
	return supplyFromModel(m), nil
} // 按主键取物资（含已软删除）

// SuppliesByIDsUnscoped 对应 Unscoped().Where("id IN ?", ids).Find。
func (r *Repository) SuppliesByIDsUnscoped(ctx context.Context, ids []int) (map[int]supplies.Supply, error) {
	t := r.q.Supply
	rows, err := t.WithContext(ctx).Unscoped().Where(t.ID.In(int64s(ids)...)).Find()
	if err != nil {
		return nil, err
	}
	out := make(map[int]supplies.Supply, len(rows))
	for _, m := range rows {
		out[int(m.ID)] = supplyFromModel(m)
	}
	return out, nil
} // 批量取物资（含已软删除）

// FirstActiveBorrow 对应 Where(BorrowRecord{SuppliesID, StudentID, Status: 1}).Or(BorrowRecord{..., Status: 3}).First。
func (r *Repository) FirstActiveBorrow(ctx context.Context, supplyID int, studentID string) (supplies.BorrowRecord, error) {
	m, err := r.q.BorrowRecord.WithContext(ctx).Where(r.borrowConds(0, 1, studentID, supplyID)...).
		Or(r.borrowConds(0, 3, studentID, supplyID)...).First()
	return firstBorrow(m, err)
} // 取进行中的申请

// firstBorrow 把 First 的结果映射为借用记录与 ErrNotFound。
func firstBorrow(m *model.BorrowRecord, err error) (supplies.BorrowRecord, error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return supplies.BorrowRecord{}, supplies.ErrNotFound
	}
	if err != nil {
		return supplies.BorrowRecord{}, err
	}
	return borrowFromModel(m), nil
} // 映射单条借用记录

// InsertBorrow 对应 Create(&borrowRecord)。
func (r *Repository) InsertBorrow(ctx context.Context, b supplies.BorrowRecord) error {
	m := borrowToModel(b)
	return r.q.BorrowRecord.WithContext(ctx).Create(&m)
} // 插入借用记录

// borrowToModel 把借用记录映射为生成模型；零值时间映射为 NULL。
func borrowToModel(b supplies.BorrowRecord) model.BorrowRecord {
	m := model.BorrowRecord{ID: int64(b.ID), Name: b.Name, Gender: b.Gender, StudentID: b.StudentID, College: b.College,
		Dormitory: b.Dormitory, Contact: b.Contact, Campus: b.Campus, SuppliesID: int64(b.SuppliesID), Count: uint64(b.Count),
		Organization: b.Organization, Status: int64(b.Status)}
	for _, p := range []struct {
		src time.Time
		dst **time.Time
	}{{b.ApplyTime, &m.ApplyTime}, {b.BorrowTime, &m.BorrowTime}, {b.ReturnTime, &m.ReturnTime}} {
		if !p.src.IsZero() {
			t := p.src
			*p.dst = &t
		}
	}
	return m
} // 借用记录映射为生成模型

// FirstBorrow 对应 Where(BorrowRecord{ID: id}).First。
func (r *Repository) FirstBorrow(ctx context.Context, id int) (supplies.BorrowRecord, error) {
	t := r.q.BorrowRecord
	do := t.WithContext(ctx)
	if id != 0 {
		do = do.Where(t.ID.Eq(int64(id)))
	}
	return firstBorrow(do.First())
} // 按主键取借用记录
