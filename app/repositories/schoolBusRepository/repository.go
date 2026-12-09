// Package schoolBusRepository 基于 GORM Gen 实现校车仓储，生成模型不出本包。
package schoolBusRepository

import (
	"context"

	"wejh-go/app/application/schoolbus"
	"wejh-go/dao/model"
	"wejh-go/dao/query"
)

// Repository 是 schoolbus.Repository 的 GORM Gen 实现。
type Repository struct {
	q *query.Query
}

// New 用给定的查询入口创建校车仓储。
func New(q *query.Query) *Repository {
	return &Repository{q: q}
} // 创建校车仓储

var _ schoolbus.Repository = (*Repository)(nil)

func toModel(b schoolbus.Bus) model.SchoolBus {
	return model.SchoolBus{ID: int64(b.ID), Line: b.Line, Departure: b.Departure, Destination: b.Destination, Type: int64(b.Type), StartTime: b.StartTime}
} // 应用层班次映射为生成模型

// Insert 对应 Create(&bus)（updated_at 由 GORM 自动写入）。
func (r *Repository) Insert(ctx context.Context, b schoolbus.Bus) error {
	m := toModel(b)
	return r.q.SchoolBus.WithContext(ctx).Create(&m)
} // 插入班次

// UpdateNonZero 对应 Model(SchoolBus{}).Where(&SchoolBus{ID: id}).Updates(&bus)。
func (r *Repository) UpdateNonZero(ctx context.Context, b schoolbus.Bus) error {
	t := r.q.SchoolBus
	do := t.WithContext(ctx)
	if b.ID != 0 {
		do = do.Where(t.ID.Eq(int64(b.ID)))
	}
	m := toModel(b)
	m.ID = 0
	_, err := do.Updates(&m)
	return err
} // 写入非零值字段

// DeleteByID 对应 Delete(SchoolBus{ID: id})。
func (r *Repository) DeleteByID(ctx context.Context, id int) error {
	t := r.q.SchoolBus
	do := t.WithContext(ctx)
	if id != 0 {
		do = do.Where(t.ID.Eq(int64(id)))
	}
	_, err := do.Delete()
	return err
} // 按主键删除班次
