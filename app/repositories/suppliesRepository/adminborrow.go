package suppliesRepository

import (
	"context"
	"errors"
	"strings"
	"time"

	"wejh-go/app/application/supplies"
	"wejh-go/dao/model"

	"gorm.io/gorm"
)

var _ supplies.AdminBorrowRepository = (*Repository)(nil)

// AdminRecordPage 复刻旧版 GetRecordByAdmin 的 GORM 链。这是有意保留的特殊 SQL（见 D-028）：
// borrow_records 与 supplies 联表后以 "borrow_records.*, supplies.*" 扫描到借用记录，
// 同名列（id、name、campus、organization）被物资表覆盖；计数与分页复用同一条链；
// choice 为 2 时按 NOW() 计算的表达式排序。Gen 的类型化 API 无法逐字表达这些行为，
// 因此在 Gen 查询入口的底层连接上开新会话执行同一条链，扫描目标为列集合相同的生成模型。
func (r *Repository) AdminRecordPage(ctx context.Context, q supplies.AdminRecordQuery) ([]supplies.BorrowRecord, int64, error) {
	db := r.q.BorrowRecord.WithContext(ctx).UnderlyingDB().Session(&gorm.Session{NewDB: true})
	query := db.Table("borrow_records").
		Select("borrow_records.*, supplies.*").
		Joins("JOIN supplies ON borrow_records.supplies_id = supplies.id").
		Where(model.BorrowRecord{ID: int64(q.ID), Campus: q.Campus, StudentID: q.StudentID})
	if q.SuppliesName != "" {
		query = query.Where("supplies.name = ?", q.SuppliesName)
	}
	if q.Spec != "" {
		query = query.Where("supplies.spec = ?", q.Spec)
	}
	if q.Status != 0 {
		// 旧版没有 ORDER BY，实际按主键顺序返回；显式写出，使分页不随执行计划变化。
		query = query.Where(model.BorrowRecord{Status: int64(q.Status)}).Order("borrow_records.id")
	} else {
		switch q.Choice {
		case 0:
			query = query.Where("status IN ?", []int{1, 2, 3, 4}).Order("status").Order("apply_time desc")
		case 1:
			query = query.Where("status IN ?", []int{1, 2}).Order("status").Order("apply_time desc")
		case 2:
			query = query.Where("status IN ?", []int{3, 4}).Order("status").Order("CASE WHEN DATE_ADD(borrow_time, INTERVAL 7 DAY) > NOW() THEN 1 ELSE 0 END, borrow_time").Order("apply_time desc")
		}
	}
	var num int64
	if err := query.Count(&num).Error; err != nil {
		return nil, 0, err
	}
	query = query.Offset((q.PageNum - 1) * q.PageSize).Limit(q.PageSize)
	var rows []*model.BorrowRecord
	if err := query.Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	out := make([]supplies.BorrowRecord, 0, len(rows))
	for _, m := range rows {
		out = append(out, borrowFromModel(m))
	}
	return out, num, nil
} // 管理端借用记录联表查询

// matchBatch 是一条 UNION ALL 语句包含的最多分支数。
const matchBatch = 100

// MatchBorrows 为每条记录执行旧版的 Where(BorrowRecord{StudentID, College, SuppliesID, Campus, Count, ApplyTime}).First，
// 并把同一页的查询合并为一条 UNION ALL（旧版每条记录一次往返）。每个分支的条件、排序与 LIMIT 1 都与旧版相同，
// 因此字段完全相同的重复记录仍取主键最小的一条。
func (r *Repository) MatchBorrows(ctx context.Context, rows []supplies.BorrowRecord) ([]supplies.BorrowRecord, error) {
	db := r.q.BorrowRecord.WithContext(ctx).UnderlyingDB().Session(&gorm.Session{NewDB: true})
	out := make([]supplies.BorrowRecord, len(rows))
	for start := 0; start < len(rows); start += matchBatch {
		batch := rows[start:min(start+matchBatch, len(rows))]
		branches := make([]any, len(batch))
		for i, b := range batch {
			cond := model.BorrowRecord{StudentID: b.StudentID, College: b.College, SuppliesID: int64(b.SuppliesID), Campus: b.Campus, Count: uint64(b.Count)}
			if !b.ApplyTime.IsZero() {
				cond.ApplyTime = &b.ApplyTime
			}
			branches[i] = db.Table("borrow_records").Select("? AS n, id, name", i).Where(cond).Order("id").Limit(1)
		}
		var found []struct {
			N    int
			ID   int
			Name string
		}
		if err := db.Raw("(?)"+strings.Repeat(" UNION ALL (?)", len(batch)-1), branches...).Scan(&found).Error; err != nil {
			return nil, err
		}
		if len(found) != len(batch) {
			return nil, supplies.ErrNotFound
		}
		for _, f := range found {
			out[start+f.N] = supplies.BorrowRecord{ID: f.ID, Name: f.Name}
		}
	}
	return out, nil
} // 批量反查真实的借用记录

// int64s 把 id 列表转换为 int64。
func int64s(ids []int) []int64 {
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		out = append(out, int64(id))
	}
	return out
} // 转换 id 类型

// BorrowsByIDs 对应 Where("id IN ?", ids).Find。
func (r *Repository) BorrowsByIDs(ctx context.Context, ids []int) ([]supplies.BorrowRecord, error) {
	t := r.q.BorrowRecord
	return borrowsFromModels(t.WithContext(ctx).Where(t.ID.In(int64s(ids)...)).Find())
} // 按 id 列表查询

// MarkBorrowed 对应 Model(BorrowRecord{}).Where(BorrowRecord{ID: id}).Updates(BorrowRecord{Status: 3, BorrowTime: now})。
func (r *Repository) MarkBorrowed(ctx context.Context, id int, at time.Time) error {
	t := r.q.BorrowRecord
	do := t.WithContext(ctx)
	if id != 0 {
		do = do.Where(t.ID.Eq(int64(id)))
	}
	_, err := do.Updates(&model.BorrowRecord{Status: 3, BorrowTime: &at})
	return err
} // 标记借出

// MarkBorrowedMany 对应 Where("id IN ?", ids).Updates(map{"status": 3, "borrow_time": now})。
func (r *Repository) MarkBorrowedMany(ctx context.Context, ids []int, at time.Time) error {
	t := r.q.BorrowRecord
	_, err := t.WithContext(ctx).Where(t.ID.In(int64s(ids)...)).Updates(map[string]interface{}{"status": 3, "borrow_time": at})
	return err
} // 批量标记借出

// MarkReturned 对应 Where(BorrowRecord{ID: id}).Updates(BorrowRecord{Status: 4, ReturnTime: now})。
func (r *Repository) MarkReturned(ctx context.Context, id int, at time.Time) error {
	t := r.q.BorrowRecord
	do := t.WithContext(ctx)
	if id != 0 {
		do = do.Where(t.ID.Eq(int64(id)))
	}
	_, err := do.Updates(&model.BorrowRecord{Status: 4, ReturnTime: &at})
	return err
} // 标记归还

// MarkReturnedMany 对应 Where("id IN ?", ids).Updates(map{"status": 4, "return_time": now})。
func (r *Repository) MarkReturnedMany(ctx context.Context, ids []int, at time.Time) error {
	t := r.q.BorrowRecord
	_, err := t.WithContext(ctx).Where(t.ID.In(int64s(ids)...)).Updates(map[string]interface{}{"status": 4, "return_time": at})
	return err
} // 批量标记归还

// SetStatus 对应 Where(BorrowRecord{ID: id}).Update("status", s)。
func (r *Repository) SetStatus(ctx context.Context, id int, status int) error {
	t := r.q.BorrowRecord
	do := t.WithContext(ctx)
	if id != 0 {
		do = do.Where(t.ID.Eq(int64(id)))
	}
	_, err := do.Update(t.Status, status)
	return err
} // 设置状态

// SetStatusMany 对应 Where("id IN ?", ids).Update("status", s)。
func (r *Repository) SetStatusMany(ctx context.Context, ids []int, status int) error {
	t := r.q.BorrowRecord
	_, err := t.WithContext(ctx).Where(t.ID.In(int64s(ids)...)).Update(t.Status, status)
	return err
} // 批量设置状态

// ResetToPending 对应 Where(BorrowRecord{ID: id}).Updates(map{"status": 1, "borrow_time": nil})。
func (r *Repository) ResetToPending(ctx context.Context, id int) error {
	t := r.q.BorrowRecord
	do := t.WithContext(ctx)
	if id != 0 {
		do = do.Where(t.ID.Eq(int64(id)))
	}
	_, err := do.Updates(map[string]interface{}{"status": 1, "borrow_time": nil})
	return err
} // 改回未审核

// ResetToPendingMany 对应 Where("id IN ?", ids).Updates(map{"status": 1, "borrow_time": nil})。
func (r *Repository) ResetToPendingMany(ctx context.Context, ids []int) error {
	t := r.q.BorrowRecord
	_, err := t.WithContext(ctx).Where(t.ID.In(int64s(ids)...)).Updates(map[string]interface{}{"status": 1, "borrow_time": nil})
	return err
} // 批量改回未审核

// ResetToBorrowing 对应 Where(BorrowRecord{ID: id}).Updates(map{"status": 3, "return_time": nil})。
func (r *Repository) ResetToBorrowing(ctx context.Context, id int) error {
	t := r.q.BorrowRecord
	do := t.WithContext(ctx)
	if id != 0 {
		do = do.Where(t.ID.Eq(int64(id)))
	}
	_, err := do.Updates(map[string]interface{}{"status": 3, "return_time": nil})
	return err
} // 改回借用中

// adjustSupply 对应 Model(Supplies{}).Unscoped().Where(Supplies{ID: sid}).Updates(map{stock/borrowed 表达式})。
func (r *Repository) adjustSupply(ctx context.Context, supplyID int, n uint, lend bool) error {
	t := r.q.Supply
	do := t.WithContext(ctx).Unscoped()
	if supplyID != 0 {
		do = do.Where(t.ID.Eq(int64(supplyID)))
	}
	var err error
	if lend {
		_, err = do.UpdateSimple(t.Stock.Sub(uint64(n)), t.Borrowed.Add(uint64(n)))
	} else {
		_, err = do.UpdateSimple(t.Stock.Add(uint64(n)), t.Borrowed.Sub(uint64(n)))
	}
	return err
} // 调整库存与借出数量

// Lend 执行 stock - n、borrowed + n。
func (r *Repository) Lend(ctx context.Context, supplyID int, n uint) error {
	return r.adjustSupply(ctx, supplyID, n, true)
} // 借出

// GiveBack 执行 stock + n、borrowed - n。
func (r *Repository) GiveBack(ctx context.Context, supplyID int, n uint) error {
	return r.adjustSupply(ctx, supplyID, n, false)
} // 归还

// UpdateBorrowNonZero 对应 Where(BorrowRecord{ID: id}).Updates(BorrowRecord{...})。
func (r *Repository) UpdateBorrowNonZero(ctx context.Context, b supplies.BorrowRecord) error {
	t := r.q.BorrowRecord
	do := t.WithContext(ctx)
	if b.ID != 0 {
		do = do.Where(t.ID.Eq(int64(b.ID)))
	}
	m := borrowToModel(b)
	m.ID = 0
	_, err := do.Updates(&m)
	return err
} // 写入非零值字段

var _ supplies.ImportExportRepository = (*Repository)(nil)

// FirstSupplyBy 对应 Where(Supplies{Name, Kind, Spec, Organization, Campus}).First（旧版 CheckSuppliesStock 的查询）。
func (r *Repository) FirstSupplyBy(ctx context.Context, name, kind, spec, organization string, campus uint8) (supplies.Supply, error) {
	m, err := r.supplyConds(r.q.Supply.WithContext(ctx), name, kind, spec, organization, campus).First()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return supplies.Supply{}, supplies.ErrNotFound
	}
	if err != nil {
		return supplies.Supply{}, err
	}
	return supplyFromModel(m), nil
} // 按条件取物资

// LendScoped 对应 Model(Supplies{}).Where(Supplies{ID: id}).Updates(map{stock - n, borrowed + n})（带软删除条件）。
func (r *Repository) LendScoped(ctx context.Context, supplyID int, n uint) error {
	t := r.q.Supply
	do := t.WithContext(ctx)
	if supplyID != 0 {
		do = do.Where(t.ID.Eq(int64(supplyID)))
	}
	_, err := do.UpdateSimple(t.Stock.Sub(uint64(n)), t.Borrowed.Add(uint64(n)))
	return err
} // 借出（不含已软删除）

// ExportBorrows 对应 Where(BorrowRecord{Campus, Organization}).Where("status = ? OR status = ?", 3, 4).Find。
func (r *Repository) ExportBorrows(ctx context.Context, campus uint8, organization string) ([]supplies.BorrowRecord, error) {
	t := r.q.BorrowRecord
	do := t.WithContext(ctx).Where(r.borrowConds(campus, 0, "", 0)...)
	if organization != "" {
		do = do.Where(t.Organization.Eq(organization))
	}
	rows, err := do.Where(t.Status.In(3, 4)).Order(t.ID).Find() // 旧版没有 ORDER BY，实际按主键顺序返回
	out, _ := borrowsFromModels(rows, nil)
	return out, err
} // 查询导出记录
