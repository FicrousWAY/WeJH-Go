// Package lessonRepository 基于 GORM Gen 实现自定义课程仓储，生成模型不出本包。
package lessonRepository

import (
	"context"

	"wejh-go/app/application/lesson"
	"wejh-go/dao/model"
	"wejh-go/dao/query"

	"gorm.io/gen/field"
)

// Repository 是 lesson.Repository 的 GORM Gen 实现。
type Repository struct {
	q *query.Query
}

// New 用给定的查询入口创建课程仓储。
func New(q *query.Query) *Repository {
	return &Repository{q: q}
} // 创建课程仓储

var _ lesson.Repository = (*Repository)(nil)

func (r *Repository) Insert(ctx context.Context, l lesson.Lesson) error {
	m := toModel(l)
	return r.q.Lesson.WithContext(ctx).Create(&m)
} // 插入课程

func (r *Repository) Find(ctx context.Context, username, term, year string) ([]lesson.Lesson, error) {
	t := r.q.Lesson
	do := t.WithContext(ctx)
	for _, c := range []struct {
		f field.String
		v string
	}{{t.Username, username}, {t.Term, term}, {t.Year, year}} {
		if c.v != "" {
			do = do.Where(c.f.Eq(c.v)) // 旧版结构体条件跳过零值字段
		}
	}
	rows, err := do.Find() // 旧版无 ORDER BY
	if err != nil {
		return nil, err
	}
	out := make([]lesson.Lesson, 0, len(rows))
	for _, m := range rows {
		out = append(out, fromModel(m))
	}
	return out, nil
} // 按非零条件查询课程

func (r *Repository) UpdateNonZero(ctx context.Context, l lesson.Lesson) error {
	t := r.q.Lesson
	do := t.WithContext(ctx)
	if l.ID != 0 {
		do = do.Where(t.ID.Eq(l.ID)) // 旧版 Where(&Lesson{ID: id}) 在 id 为 0 时不加条件
	}
	do = do.Where(t.Username.Eq(l.Username)) // Q-004：只更新属于该用户的课程
	m := toModel(l)
	m.ID = 0                 // 主键只作条件
	_, err := do.Updates(&m) // 跳过零值字段
	return err
} // 只更新该用户课程的非零值字段

func (r *Repository) Delete(ctx context.Context, id int64, username string) error {
	t := r.q.Lesson
	do := t.WithContext(ctx)
	if id != 0 {
		do = do.Where(t.ID.Eq(id)) // 旧版 Delete(Lesson{ID: id}) 在 id 为 0 时不加条件
	}
	_, err := do.Where(t.Username.Eq(username)).Delete() // Q-004：只删除属于该用户的课程
	return err
} // 按主键删除该用户的课程

func toModel(l lesson.Lesson) model.Lesson {
	return model.Lesson{ID: l.ID, Username: l.Username, Campus: l.Campus, LessonName: l.LessonName, LessonPlace: l.LessonPlace,
		Sections: l.Sections, Week: l.Week, Weekday: l.Weekday, Term: l.Term, Year: l.Year}
} // 应用层课程映射为生成模型

func fromModel(m *model.Lesson) lesson.Lesson {
	return lesson.Lesson{ID: m.ID, Username: m.Username, Campus: m.Campus, LessonName: m.LessonName, LessonPlace: m.LessonPlace,
		Sections: m.Sections, Week: m.Week, Weekday: m.Weekday, Term: m.Term, Year: m.Year}
} // 生成模型映射为应用层课程
