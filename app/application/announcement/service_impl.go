package announcement

import (
	"context"
	"time"
)

// service 是公告应用 API 的实现：业务规则在此，持久化经 Repository 完成。
type service struct {
	repo Repository
	now  func() time.Time
}

// NewService 创建公告服务；发布时间取自当前时间，与旧版 CreateAnnouncement 一致。
func NewService(repo Repository) Service {
	return &service{repo: repo, now: time.Now}
} // 创建公告服务

func (s *service) List(ctx context.Context, limit int) ([]Announcement, error) {
	rows, err := s.repo.List(ctx, limit)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		return nil, nil
	}
	out := make([]Announcement, 0, len(rows))
	for _, r := range rows {
		a := Announcement{ID: r.ID, Title: r.Title, Content: r.Content}
		if r.PublishTime != nil {
			a.PublishTime = *r.PublishTime // NULL 读作零值时间，与旧版非指针模型一致
		}
		out = append(out, a)
	}
	return out, nil
} // 查询公告列表

func (s *service) Create(ctx context.Context, cmd CreateCommand) error {
	now := s.now()
	return s.repo.Insert(ctx, Record{Title: cmd.Title, Content: cmd.Content, PublishTime: &now})
} // 以当前时间为发布时间创建公告

func (s *service) Update(ctx context.Context, cmd UpdateCommand) error {
	return s.repo.UpdateNonZero(ctx, cmd.ID, cmd.Title, cmd.Content)
} // 更新公告的非零值字段

func (s *service) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
} // 按主键删除公告
