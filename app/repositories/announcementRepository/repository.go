// Package announcementRepository 基于 GORM Gen 生成的查询对象实现公告仓储，
// 在生成的持久化模型与应用层 Record 之间显式映射，生成模型不出本包。
package announcementRepository

import (
	"context"

	"wejh-go/app/application/announcement"
	"wejh-go/dao/model"
	"wejh-go/dao/query"
)

// Repository 是 announcement.Repository 的 GORM Gen 实现。
type Repository struct {
	q *query.Query
}

// New 用给定的查询入口创建公告仓储。
func New(q *query.Query) *Repository {
	return &Repository{q: q}
} // 创建公告仓储

var _ announcement.Repository = (*Repository)(nil)

func (r *Repository) List(ctx context.Context, limit int) ([]announcement.Record, error) {
	a := r.q.Announcement
	rows, err := a.WithContext(ctx).Limit(limit).Find() // 旧版无 ORDER BY，这里同样不排序
	if err != nil {
		return nil, err
	}
	out := make([]announcement.Record, 0, len(rows))
	for _, m := range rows {
		out = append(out, announcement.Record{ID: int(m.ID), Title: m.Title, Content: m.Content, PublishTime: m.PublishTime})
	}
	return out, nil
} // 不排序地查询前 limit 条公告

func (r *Repository) Insert(ctx context.Context, rec announcement.Record) error {
	return r.q.Announcement.WithContext(ctx).Create(&model.Announcement{
		ID: int64(rec.ID), Title: rec.Title, Content: rec.Content, PublishTime: rec.PublishTime,
	})
} // 插入一条公告

func (r *Repository) UpdateNonZero(ctx context.Context, id int, title, content string) error {
	a := r.q.Announcement
	do := a.WithContext(ctx)
	if id != 0 {
		do = do.Where(a.ID.Eq(int64(id))) // 旧版 Where(&Announcement{ID: id}) 在 id 为 0 时不加条件
	}
	_, err := do.Updates(&model.Announcement{Title: title, Content: content}) // 结构体 Updates 跳过零值字段
	return err
} // 只更新非零值字段

func (r *Repository) Delete(ctx context.Context, id int) error {
	a := r.q.Announcement
	do := a.WithContext(ctx)
	if id != 0 {
		do = do.Where(a.ID.Eq(int64(id))) // 旧版 Delete(Announcement{ID: id}) 在 id 为 0 时不加条件
	}
	_, err := do.Delete()
	return err
} // 按主键删除公告
