// Package schoolbus 定义校车班次维护用例的新应用 API 与仓储端口；旧版 HTTP 协议由 app/compat/legacy 适配。
package schoolbus

import "context"

// Bus 是一条校车班次；StartTime 为 "15:04:05" 格式的字符串（与旧版一致，由适配层校验格式）。
type Bus struct {
	ID          int
	Line        string
	Departure   string
	Destination string
	Type        int // 1 工作日 2 周末
	StartTime   string
}

// Repository 是校车的仓储端口。写入时 updated_at 由 GORM 自动设为当前时间（旧版模型同名字段的效果）。
type Repository interface {
	Insert(ctx context.Context, b Bus) error
	// UpdateNonZero 按主键写入非零值字段；id 为 0 时不加条件。
	UpdateNonZero(ctx context.Context, b Bus) error
	DeleteByID(ctx context.Context, id int) error
}

// Service 是校车班次维护的新应用 API。
type Service interface {
	Create(ctx context.Context, b Bus) error
	Update(ctx context.Context, b Bus) error
	Delete(ctx context.Context, id int) error
}

// service 是校车 API 的实现；本用例没有额外业务规则，直接委托仓储。
type service struct {
	repo Repository
}

// NewService 创建校车服务。
func NewService(repo Repository) Service {
	return &service{repo: repo}
} // 创建校车服务

func (s *service) Create(ctx context.Context, b Bus) error {
	b.ID = 0
	return s.repo.Insert(ctx, b)
} // 新增班次

func (s *service) Update(ctx context.Context, b Bus) error {
	return s.repo.UpdateNonZero(ctx, b)
} // 修改班次

func (s *service) Delete(ctx context.Context, id int) error {
	return s.repo.DeleteByID(ctx, id)
} // 删除班次
