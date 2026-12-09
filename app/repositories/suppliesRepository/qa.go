// Package suppliesRepository 基于 GORM Gen 实现物资借用相关仓储，生成模型不出本包。
package suppliesRepository

import (
	"context"

	"wejh-go/app/application/supplies"
	"wejh-go/dao/model"
	"wejh-go/dao/query"
)

// Repository 是物资借用各仓储端口的 GORM Gen 实现。
type Repository struct {
	q *query.Query
}

// New 用给定的查询入口创建物资借用仓储。
func New(q *query.Query) *Repository {
	return &Repository{q: q}
} // 创建物资借用仓储

var _ supplies.QARepository = (*Repository)(nil)

func qaFromModel(m *model.Qa) supplies.QA {
	qa := supplies.QA{ID: int(m.ID), Title: m.Title, Content: m.Content, Publisher: m.Publisher}
	if m.PublishTime != nil {
		qa.PublishTime = *m.PublishTime
	}
	return qa
} // 生成模型映射为问答

func qasFromModels(rows []*model.Qa, err error) ([]supplies.QA, error) {
	if err != nil {
		return nil, err
	}
	out := make([]supplies.QA, 0, len(rows))
	for _, m := range rows {
		out = append(out, qaFromModel(m))
	}
	return out, nil
} // 批量映射问答

// InsertQA 对应 Create(&qa)。
func (r *Repository) InsertQA(ctx context.Context, qa supplies.QA) error {
	pt := qa.PublishTime
	return r.q.Qa.WithContext(ctx).Create(&model.Qa{Title: qa.Title, Content: qa.Content, PublishTime: &pt, Publisher: qa.Publisher})
} // 插入问答

// QAsByPublisher 对应 Where("publisher = ?", p).Find。
func (r *Repository) QAsByPublisher(ctx context.Context, publisher string) ([]supplies.QA, error) {
	t := r.q.Qa
	return qasFromModels(t.WithContext(ctx).Where(t.Publisher.Eq(publisher)).Find())
} // 按发布方查询

// AllQAsByPublisherOrder 对应 Order("publisher").Find。
func (r *Repository) AllQAsByPublisherOrder(ctx context.Context) ([]supplies.QA, error) {
	t := r.q.Qa
	return qasFromModels(t.WithContext(ctx).Order(t.Publisher).Find())
} // 按发布方排序查询全部

// FirstQA 对应 Where(&QA{ID: id}).First。
func (r *Repository) FirstQA(ctx context.Context, id int) (supplies.QA, error) {
	t := r.q.Qa
	do := t.WithContext(ctx)
	if id != 0 {
		do = do.Where(t.ID.Eq(int64(id)))
	}
	m, err := do.First()
	if err != nil {
		return supplies.QA{}, err
	}
	return qaFromModel(m), nil
} // 按主键取问答

// UpdateQANonZero 对应 Model(&qa).Updates(qa)：主键为条件，非零值字段写入。
func (r *Repository) UpdateQANonZero(ctx context.Context, qa supplies.QA) error {
	t := r.q.Qa
	do := t.WithContext(ctx)
	if qa.ID != 0 {
		do = do.Where(t.ID.Eq(int64(qa.ID)))
	}
	m := model.Qa{Title: qa.Title, Content: qa.Content, Publisher: qa.Publisher}
	if !qa.PublishTime.IsZero() {
		pt := qa.PublishTime
		m.PublishTime = &pt
	}
	_, err := do.Updates(&m)
	return err
} // 写入非零值字段

// DeleteQA 对应 Delete(QA{ID: id})。
func (r *Repository) DeleteQA(ctx context.Context, id int) error {
	t := r.q.Qa
	do := t.WithContext(ctx)
	if id != 0 {
		do = do.Where(t.ID.Eq(int64(id)))
	}
	_, err := do.Delete()
	return err
} // 按主键删除问答
