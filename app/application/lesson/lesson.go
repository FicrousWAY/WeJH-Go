// Package lesson 定义自定义课程用例的新应用 API 与仓储端口；旧版 HTTP 协议由 app/compat/legacy 适配。
package lesson

import "context"

// Lesson 是自定义课程，与持久化模型及旧版 JSON DTO 解耦。
type Lesson struct {
	ID          int64
	Username    string
	Campus      string
	LessonName  string
	LessonPlace string
	Sections    string
	Week        string
	Weekday     string
	Term        string
	Year        string
}

// Repository 是课程服务依赖的仓储端口。
//
// 语义与旧版 lessonServices 一致：Find 以非零值字段（用户名、学期、学年）为条件、不排序；
// UpdateNonZero 按主键与用户名只写入非零值字段；Delete 按主键与用户名删除。
// 旧版更新与删除都不校验课程归属（Q-004）；按 D-049 修复为只作用于本人课程，
// 不属于本人或不存在的 id 不产生任何写入，接口仍返回成功（与旧版对不存在 id 的处理一致）。
type Repository interface {
	Insert(ctx context.Context, l Lesson) error
	Find(ctx context.Context, username, term, year string) ([]Lesson, error)
	UpdateNonZero(ctx context.Context, l Lesson) error
	Delete(ctx context.Context, id int64, username string) error
}

// Service 是自定义课程的新应用 API。List 无数据时返回非 nil 空切片，出错时返回 nil。
type Service interface {
	Create(ctx context.Context, l Lesson) error
	List(ctx context.Context, username, term, year string) ([]Lesson, error)
	Update(ctx context.Context, l Lesson) error
	Delete(ctx context.Context, id int64, username string) error
}

// service 是课程 API 的实现；本用例没有额外业务规则，直接委托仓储。
type service struct {
	repo Repository
}

// NewService 创建课程服务。
func NewService(repo Repository) Service {
	return &service{repo: repo}
} // 创建课程服务

func (s *service) Create(ctx context.Context, l Lesson) error {
	l.ID = 0 // 主键由数据库生成
	return s.repo.Insert(ctx, l)
} // 创建课程

func (s *service) List(ctx context.Context, username, term, year string) ([]Lesson, error) {
	return s.repo.Find(ctx, username, term, year)
} // 查询用户某学期的课程

func (s *service) Update(ctx context.Context, l Lesson) error {
	return s.repo.UpdateNonZero(ctx, l)
} // 更新该用户课程的非零值字段（l.Username 为归属条件）

func (s *service) Delete(ctx context.Context, id int64, username string) error {
	return s.repo.Delete(ctx, id, username)
} // 按主键删除该用户的课程
