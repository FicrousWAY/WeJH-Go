// Package noticeRepository 基于 GORM Gen 实现通知仓储，生成模型不出本包。
package noticeRepository

import (
	"context"

	"wejh-go/app/application/notice"
	"wejh-go/dao/model"
	"wejh-go/dao/query"
)

// Repository 是 notice.Repository 的 GORM Gen 实现。
type Repository struct {
	q *query.Query
}

// New 用给定的查询入口创建通知仓储。
func New(q *query.Query) *Repository {
	return &Repository{q: q}
} // 创建通知仓储

var _ notice.Repository = (*Repository)(nil)

// Insert 对应 Create(&record)。
func (r *Repository) Insert(ctx context.Context, n notice.Notice) error {
	t := n.PublishTime
	return r.q.Notice.WithContext(ctx).Create(&model.Notice{Title: n.Title, PublishTime: &t, Img1: n.Img1, Img2: n.Img2, Img3: n.Img3,
		Publisher: n.Publisher, Content: n.Content})
} // 插入通知

// FirstByID 对应 Where(LostAndFoundRecord{ID: id}).First(&notice)：条件落在当前表 notices.id 上。
func (r *Repository) FirstByID(ctx context.Context, id int) (notice.Notice, error) {
	t := r.q.Notice
	do := t.WithContext(ctx)
	if id != 0 {
		do = do.Where(t.ID.Eq(int64(id)))
	}
	m, err := do.First()
	if err != nil {
		return notice.Notice{}, err
	}
	return fromModel(m), nil
} // 按主键取通知

// UpdateTitleContent 对应 Model(Notice{}).Select("title","content").Where(&LostAndFoundRecord{ID: id}).Updates(&record)。
func (r *Repository) UpdateTitleContent(ctx context.Context, id int, title, content string) error {
	t := r.q.Notice
	do := t.WithContext(ctx)
	if id != 0 {
		do = do.Where(t.ID.Eq(int64(id)))
	}
	_, err := do.Select(t.Title, t.Content).Updates(&model.Notice{Title: title, Content: content})
	return err
} // 写入标题与内容（含零值）

// DeleteByID 对应 Delete(Notice{ID: id})。
func (r *Repository) DeleteByID(ctx context.Context, id int) error {
	t := r.q.Notice
	do := t.WithContext(ctx)
	if id != 0 {
		do = do.Where(t.ID.Eq(int64(id)))
	}
	_, err := do.Delete()
	return err
} // 按主键删除通知

// ListAll 对应 Order("publish_time desc").Find。
func (r *Repository) ListAll(ctx context.Context) ([]notice.Notice, error) {
	t := r.q.Notice
	return fromModels(t.WithContext(ctx).Order(t.PublishTime.Desc()).Find())
} // 按发布时间降序查询全部通知

// ListByPublisher 对应 Where(Notice{Publisher: p}).Order("publish_time desc").Find。
func (r *Repository) ListByPublisher(ctx context.Context, publisher string) ([]notice.Notice, error) {
	t := r.q.Notice
	do := t.WithContext(ctx)
	if publisher != "" {
		do = do.Where(t.Publisher.Eq(publisher))
	}
	return fromModels(do.Order(t.PublishTime.Desc()).Find())
} // 按发布者查询通知

func fromModels(rows []*model.Notice, err error) ([]notice.Notice, error) {
	if err != nil {
		return nil, err
	}
	out := make([]notice.Notice, 0, len(rows))
	for _, m := range rows {
		out = append(out, fromModel(m))
	}
	return out, nil
} // 批量映射通知

func fromModel(m *model.Notice) notice.Notice {
	n := notice.Notice{ID: int(m.ID), Title: m.Title, Img1: m.Img1, Img2: m.Img2, Img3: m.Img3, Publisher: m.Publisher, Content: m.Content}
	if m.PublishTime != nil {
		n.PublishTime = *m.PublishTime
	}
	return n
} // 生成模型映射为应用层通知
