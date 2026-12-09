// Package lostFoundRepository 基于 GORM Gen 实现失物招领仓储，生成模型不出本包。
package lostFoundRepository

import (
	"context"

	"wejh-go/app/application/lostfound"
	"wejh-go/dao/model"
	"wejh-go/dao/query"
)

// Repository 是 lostfound.Repository 的 GORM Gen 实现。
type Repository struct {
	q *query.Query
}

// New 用给定的查询入口创建失物招领仓储。
func New(q *query.Query) *Repository {
	return &Repository{q: q}
} // 创建失物招领仓储

var _ lostfound.Repository = (*Repository)(nil)

// filtered 对应旧版 Where(LostAndFoundRecord{Campus, Kind, Publisher}).Where(map{"type": b}).Not("is_processed", true)。
func (r *Repository) filtered(ctx context.Context, f lostfound.Filter) query.ILostAndFoundRecordDo {
	t := r.q.LostAndFoundRecord
	do := t.WithContext(ctx)
	if f.Campus != "" {
		do = do.Where(t.Campus.Eq(f.Campus))
	}
	if f.Kind != "" {
		do = do.Where(t.Kind.Eq(f.Kind))
	}
	if f.Publisher != "" {
		do = do.Where(t.Publisher.Eq(f.Publisher))
	}
	if f.Type != nil {
		do = do.Where(t.Type.Is(*f.Type))
	}
	return do.Not(t.IsProcessed.Is(true))
} // 构造列表条件

// List 对应 ….Limit(pageSize).Offset((pageNum-1)*pageSize).Order("publish_time desc").Find。
func (r *Repository) List(ctx context.Context, f lostfound.Filter, pageNum, pageSize int) ([]lostfound.Record, error) {
	t := r.q.LostAndFoundRecord
	rows, err := r.filtered(ctx, f).Limit(pageSize).Offset((pageNum - 1) * pageSize).Order(t.PublishTime.Desc()).Find()
	if err != nil {
		return nil, err
	}
	out := make([]lostfound.Record, 0, len(rows))
	for _, m := range rows {
		out = append(out, fromModel(m))
	}
	return out, nil
} // 分页查询

// Count 对应 Model(LostAndFoundRecord{})….Count。
func (r *Repository) Count(ctx context.Context, f lostfound.Filter) (int64, error) {
	return r.filtered(ctx, f).Count()
} // 计数

// Kinds 对应 Where(LostKind{}).Find（无条件、不排序）。
func (r *Repository) Kinds(ctx context.Context) ([]lostfound.Kind, error) {
	rows, err := r.q.LostKind.WithContext(ctx).Find()
	if err != nil {
		return nil, err
	}
	out := make([]lostfound.Kind, 0, len(rows))
	for _, m := range rows {
		out = append(out, lostfound.Kind{ID: int(m.ID), KindName: m.KindName})
	}
	return out, nil
} // 查询类别

// FirstByID 对应 Where(LostAndFoundRecord{ID: id}).First。
func (r *Repository) FirstByID(ctx context.Context, id int) (lostfound.Record, error) {
	t := r.q.LostAndFoundRecord
	do := t.WithContext(ctx)
	if id != 0 {
		do = do.Where(t.ID.Eq(int64(id)))
	}
	m, err := do.First()
	if err != nil {
		return lostfound.Record{}, err
	}
	return fromModel(m), nil
} // 按主键取记录

// Insert 对应 Create(&record)。
func (r *Repository) Insert(ctx context.Context, rec lostfound.Record) error {
	m := toModel(rec)
	return r.q.LostAndFoundRecord.WithContext(ctx).Create(&m)
} // 插入记录

// UpdateEditable 对应 Select("*").Omit("id","type","publish_time","publisher").Where(&LostAndFoundRecord{ID: id}).Updates(&record)。
func (r *Repository) UpdateEditable(ctx context.Context, id int, rec lostfound.Record) error {
	t := r.q.LostAndFoundRecord
	do := t.WithContext(ctx)
	if id != 0 {
		do = do.Where(t.ID.Eq(int64(id)))
	}
	m := toModel(rec)
	m.ID = 0
	_, err := do.Select(t.Campus, t.Kind, t.IsProcessed, t.Img1, t.Img2, t.Img3, t.ItemName, t.LostOrFoundPlace,
		t.LostOrFoundTime, t.PickupPlace, t.Contact, t.Introduction).Updates(&m)
	return err
} // 写入可编辑字段（含零值）

func toModel(rec lostfound.Record) model.LostAndFoundRecord {
	m := model.LostAndFoundRecord{ID: int64(rec.ID), Type: rec.Type, Campus: rec.Campus, Kind: rec.Kind, IsProcessed: rec.IsProcessed,
		Img1: rec.Img1, Img2: rec.Img2, Img3: rec.Img3, Publisher: rec.Publisher, ItemName: rec.ItemName, LostOrFoundPlace: rec.LostOrFoundPlace,
		LostOrFoundTime: rec.LostOrFoundTime, PickupPlace: rec.PickupPlace, Contact: rec.Contact, Introduction: rec.Introduction}
	if !rec.PublishTime.IsZero() {
		pt := rec.PublishTime
		m.PublishTime = &pt
	}
	return m
} // 应用层记录映射为生成模型

func fromModel(m *model.LostAndFoundRecord) lostfound.Record {
	rec := lostfound.Record{ID: int(m.ID), Type: m.Type, Campus: m.Campus, Kind: m.Kind, IsProcessed: m.IsProcessed, Img1: m.Img1, Img2: m.Img2,
		Img3: m.Img3, Publisher: m.Publisher, ItemName: m.ItemName, LostOrFoundPlace: m.LostOrFoundPlace, LostOrFoundTime: m.LostOrFoundTime,
		PickupPlace: m.PickupPlace, Contact: m.Contact, Introduction: m.Introduction}
	if m.PublishTime != nil {
		rec.PublishTime = *m.PublishTime
	}
	return rec
} // 生成模型映射为应用层记录
