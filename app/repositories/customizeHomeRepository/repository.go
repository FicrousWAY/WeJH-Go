// Package customizeHomeRepository 基于 GORM Gen 实现自定义首页仓储，生成模型不出本包。
package customizeHomeRepository

import (
	"context"
	"errors"

	"wejh-go/app/application/customizehome"
	"wejh-go/dao/model"
	"wejh-go/dao/query"

	"gorm.io/gorm"
)

// Repository 是 customizehome.Repository 的 GORM Gen 实现。
type Repository struct {
	q *query.Query
}

// New 用给定的查询入口创建自定义首页仓储。
func New(q *query.Query) *Repository {
	return &Repository{q: q}
} // 创建自定义首页仓储

var _ customizehome.Repository = (*Repository)(nil)

func (r *Repository) FirstByUsername(ctx context.Context, username string) (customizehome.Record, error) {
	t := r.q.CustomizeHome
	do := t.WithContext(ctx)
	if username != "" {
		do = do.Where(t.Username.Eq(username)) // 旧版结构体条件在用户名为空时不加条件
	}
	m, err := do.First() // 与旧版 First 相同：ORDER BY id LIMIT 1
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return customizehome.Record{}, customizehome.ErrNotFound
	}
	if err != nil {
		return customizehome.Record{}, err
	}
	return customizehome.Record{ID: m.ID, Username: m.Username, Content: m.Content}, nil
} // 按用户名取第一条首页记录

func (r *Repository) Insert(ctx context.Context, rec customizehome.Record) error {
	return r.q.CustomizeHome.WithContext(ctx).Create(&model.CustomizeHome{ID: rec.ID, Username: rec.Username, Content: rec.Content})
} // 插入首页记录

func (r *Repository) UpdateNonZero(ctx context.Context, rec customizehome.Record) error {
	t := r.q.CustomizeHome
	do := t.WithContext(ctx)
	if rec.ID != 0 {
		do = do.Where(t.ID.Eq(rec.ID)) // 旧版 Where(&CustomizeHome{ID: id}) 在 id 为 0 时不加条件
	}
	_, err := do.Updates(&model.CustomizeHome{Username: rec.Username, Content: rec.Content}) // 跳过零值字段
	return err
} // 只更新非零值字段
