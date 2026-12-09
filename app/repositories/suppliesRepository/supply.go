package suppliesRepository

import (
	"context"
	"errors"

	"wejh-go/app/application/supplies"
	"wejh-go/dao/model"
	"wejh-go/dao/query"

	"gorm.io/gorm"
)

var _ supplies.SupplyRepository = (*Repository)(nil)

func supplyFromModel(m *model.Supply) supplies.Supply {
	return supplies.Supply{ID: int(m.ID), Name: m.Name, Kind: m.Kind, Spec: m.Spec, Campus: m.Campus, Organization: m.Organization,
		Stock: uint(m.Stock), Borrowed: uint(m.Borrowed), Img: m.Img, Deleted: m.DeletedAt.Valid}
} // 生成模型映射为物资

// supplyConds 对应旧版 Where(models.Supplies{...})：只把非零值字段作为条件。
func (r *Repository) supplyConds(do query.ISupplyDo, name, kind, spec, organization string, campus uint8) query.ISupplyDo {
	t := r.q.Supply
	if name != "" {
		do = do.Where(t.Name.Eq(name))
	}
	if kind != "" {
		do = do.Where(t.Kind.Eq(kind))
	}
	if spec != "" {
		do = do.Where(t.Spec.Eq(spec))
	}
	if campus != 0 {
		do = do.Where(t.Campus.Eq(campus))
	}
	if organization != "" {
		do = do.Where(t.Organization.Eq(organization))
	}
	return do
} // 构造物资结构体条件

// ListSupplies 对应 [Unscoped().]Where(Supplies{Kind: "正装", Campus, Organization}).Find。
func (r *Repository) ListSupplies(ctx context.Context, campus uint8, organization string, unscoped bool) ([]supplies.Supply, error) {
	do := r.q.Supply.WithContext(ctx)
	if unscoped {
		do = do.Unscoped()
	}
	rows, err := r.supplyConds(do, "", "正装", "", organization, campus).Find()
	if err != nil {
		return nil, err
	}
	out := make([]supplies.Supply, 0, len(rows))
	for _, m := range rows {
		out = append(out, supplyFromModel(m))
	}
	return out, nil
} // 查询物资

// InsertSupply 对应 Create(&record)。
func (r *Repository) InsertSupply(ctx context.Context, s supplies.Supply) error {
	return r.q.Supply.WithContext(ctx).Create(&model.Supply{Name: s.Name, Kind: s.Kind, Spec: s.Spec, Campus: s.Campus,
		Organization: s.Organization, Stock: uint64(s.Stock), Borrowed: uint64(s.Borrowed), Img: s.Img})
} // 插入物资

// exists 把 First 的结果映射为是否存在。
func exists(err error) (bool, error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	return err == nil, err
} // 判断是否查到记录

// SupplyExists 对应旧版 CheckSupplies 的查询（返回值取反前的“是否存在”）。
func (r *Repository) SupplyExists(ctx context.Context, name, kind, spec, organization string, campus uint8) (bool, error) {
	_, err := r.supplyConds(r.q.Supply.WithContext(ctx), name, kind, spec, organization, campus).First()
	return exists(err)
} // 查询规格是否存在

// NoOtherSupply 对应 Where(Supplies{Name, Kind, Organization, Campus}).Not("id = ?", id).First。
func (r *Repository) NoOtherSupply(ctx context.Context, id int, name, kind, organization string, campus uint8) (bool, error) {
	t := r.q.Supply
	_, err := r.supplyConds(t.WithContext(ctx), name, kind, "", organization, campus).Not(t.ID.Eq(int64(id))).First()
	found, err := exists(err)
	if err != nil {
		return false, err
	}
	return !found, nil
} // 查询是否没有其他同名规格

// LastSupplyID 对应 Order("id DESC").Where(Supplies{...}).First。
func (r *Repository) LastSupplyID(ctx context.Context, campus uint8, organization, kind, name, spec string) (int, error) {
	t := r.q.Supply
	m, err := r.supplyConds(t.WithContext(ctx), name, kind, spec, organization, campus).Order(t.ID.Desc()).First()
	if err != nil {
		return 0, err
	}
	return int(m.ID), nil
} // 取 id 最大的规格

// AddStock 对应 Model(Supplies{}).Where(Supplies{ID: id}).Updates(map{"stock": Expr("stock + ?", n)})。
func (r *Repository) AddStock(ctx context.Context, id int, n uint) error {
	t := r.q.Supply
	do := t.WithContext(ctx)
	if id != 0 {
		do = do.Where(t.ID.Eq(int64(id)))
	}
	_, err := do.UpdateSimple(t.Stock.Add(uint64(n)))
	return err
} // 累加库存

// FirstSupply 对应 Where(Supplies{ID: id}).First。
func (r *Repository) FirstSupply(ctx context.Context, id int) (supplies.Supply, error) {
	t := r.q.Supply
	do := t.WithContext(ctx)
	if id != 0 {
		do = do.Where(t.ID.Eq(int64(id)))
	}
	m, err := do.First()
	if err != nil {
		return supplies.Supply{}, err
	}
	return supplyFromModel(m), nil
} // 按主键取物资

// UpdateSupplyColumns 对应 Select("*").Omit("id","kind","organization","borrowed").Where(&Supplies{ID: id}).Updates(&record)。
func (r *Repository) UpdateSupplyColumns(ctx context.Context, id int, s supplies.Supply) error {
	t := r.q.Supply
	do := t.WithContext(ctx)
	if id != 0 {
		do = do.Where(t.ID.Eq(int64(id)))
	}
	_, err := do.Select(t.Name, t.Spec, t.Campus, t.Stock, t.Img, t.DeletedAt).
		Updates(&model.Supply{Name: s.Name, Spec: s.Spec, Campus: s.Campus, Stock: uint64(s.Stock), Img: s.Img})
	return err
} // 覆盖写入物资

// SoftDeleteSupply 对应 Delete(&record)：设置 deleted_at。
func (r *Repository) SoftDeleteSupply(ctx context.Context, id int) error {
	t := r.q.Supply
	_, err := t.WithContext(ctx).Where(t.ID.Eq(int64(id))).Delete()
	return err
} // 软删除物资

// HardDeleteSupply 对应 Unscoped().Delete(&record)。
func (r *Repository) HardDeleteSupply(ctx context.Context, id int) error {
	t := r.q.Supply
	_, err := t.WithContext(ctx).Unscoped().Where(t.ID.Eq(int64(id))).Delete()
	return err
} // 硬删除物资

// FirstBorrowBySupply 对应 Where(BorrowRecord{SuppliesID: sid}).First。
func (r *Repository) FirstBorrowBySupply(ctx context.Context, supplyID int) (supplies.BorrowRecord, error) {
	t := r.q.BorrowRecord
	do := t.WithContext(ctx)
	if supplyID != 0 {
		do = do.Where(t.SuppliesID.Eq(int64(supplyID)))
	}
	m, err := do.First()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return supplies.BorrowRecord{}, supplies.ErrNotFound
	}
	if err != nil {
		return supplies.BorrowRecord{}, err
	}
	return supplies.BorrowRecord{ID: int(m.ID), SuppliesID: int(m.SuppliesID), Status: int(m.Status), Contact: m.Contact}, nil
} // 取物资的第一条借用记录

// BorrowsBySupply 对应 Where(BorrowRecord{SuppliesID: sid}).Find。
func (r *Repository) BorrowsBySupply(ctx context.Context, supplyID int) ([]supplies.BorrowRecord, error) {
	t := r.q.BorrowRecord
	do := t.WithContext(ctx)
	if supplyID != 0 {
		do = do.Where(t.SuppliesID.Eq(int64(supplyID)))
	}
	rows, err := do.Find()
	if err != nil {
		return nil, err
	}
	out := make([]supplies.BorrowRecord, 0, len(rows))
	for _, m := range rows {
		out = append(out, supplies.BorrowRecord{ID: int(m.ID), SuppliesID: int(m.SuppliesID), Status: int(m.Status), Contact: m.Contact})
	}
	return out, nil
} // 查询物资的全部借用记录

// DeleteBorrow 对应 Model(BorrowRecord{}).Delete(&record)（按主键）。
func (r *Repository) DeleteBorrow(ctx context.Context, id int) error {
	t := r.q.BorrowRecord
	_, err := t.WithContext(ctx).Where(t.ID.Eq(int64(id))).Delete()
	return err
} // 删除借用记录
