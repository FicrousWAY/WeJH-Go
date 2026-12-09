// Package applistRepository 基于 GORM Gen 生成的查询对象实现应用列表仓储，
// 在生成的持久化模型与应用层类型之间显式映射，生成模型不出本包。
package applistRepository

import (
	"context"

	"wejh-go/app/application/applist"
	"wejh-go/dao/model"
	"wejh-go/dao/query"
)

// Repository 是 applist.Repository 的 GORM Gen 实现。
type Repository struct {
	q *query.Query
}

// New 用给定的查询入口创建应用列表仓储。
func New(q *query.Query) *Repository {
	return &Repository{q: q}
} // 创建应用列表仓储

var _ applist.Repository = (*Repository)(nil)

func (r *Repository) List(ctx context.Context, limit int) ([]applist.AppList, error) {
	rows, err := r.q.AppList.WithContext(ctx).Limit(limit).Find() // 旧版无 ORDER BY，这里同样不排序
	if err != nil {
		return nil, err
	}
	out := make([]applist.AppList, 0, len(rows))
	for _, m := range rows {
		out = append(out, applist.AppList{ID: m.ID, Title: m.Title, Route: m.Route, BackgroundColor: m.BackgroundColor, Icon: m.Icon, Require: m.Require})
	}
	return out, nil
} // 不排序地查询前 limit 条应用列表项

func (r *Repository) Insert(ctx context.Context, a applist.AppList) error {
	return r.q.AppList.WithContext(ctx).Create(&model.AppList{
		ID: a.ID, Title: a.Title, Route: a.Route, BackgroundColor: a.BackgroundColor, Icon: a.Icon, Require: a.Require,
	})
} // 插入一条应用列表项

func (r *Repository) UpdateNonZero(ctx context.Context, a applist.AppList) error {
	t := r.q.AppList
	do := t.WithContext(ctx)
	if a.ID != 0 {
		do = do.Where(t.ID.Eq(a.ID)) // 旧版 Where(&AppList{ID: id}) 在 id 为 0 时不加条件
	}
	_, err := do.Updates(&model.AppList{ // 结构体 Updates 跳过零值字段；主键只作条件
		Title: a.Title, Route: a.Route, BackgroundColor: a.BackgroundColor, Icon: a.Icon, Require: a.Require,
	})
	return err
} // 只更新非零值字段

func (r *Repository) Delete(ctx context.Context, id int64) error {
	t := r.q.AppList
	do := t.WithContext(ctx)
	if id != 0 {
		do = do.Where(t.ID.Eq(id)) // 旧版 Delete(AppList{ID: id}) 在 id 为 0 时不加条件
	}
	_, err := do.Delete()
	return err
} // 按主键删除应用列表项
