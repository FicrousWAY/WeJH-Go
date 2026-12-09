// Package applist 定义应用列表用例的新应用 API：类型化的输入、结果、服务接口与仓储端口。
// 旧版 HTTP 协议由 app/compat/legacy 适配，本包不依赖 gin 或任何传输层类型。
package applist

import "context"

// AppList 是应用列表项，与持久化模型及旧版 JSON DTO 解耦。
type AppList struct {
	ID              int64
	Title           string
	Route           string
	BackgroundColor string
	Icon            string
	Require         string
}

// CreateCommand 是创建应用列表项的输入（ID 由数据库生成）。
type CreateCommand struct {
	Title           string
	Route           string
	BackgroundColor string
	Icon            string
	Require         string
}

// UpdateCommand 是更新应用列表项的输入；只写入非零值字段，ID 为 0 时与旧版一样报错（缺少 WHERE 条件）。
type UpdateCommand struct {
	ID              int64
	Title           string
	Route           string
	BackgroundColor string
	Icon            string
	Require         string
}

// Service 是应用列表的新应用 API。
//
// List 在没有数据时返回非 nil 的空切片，仅在出错时返回 nil，与旧版 GORM Find 行为一致。
type Service interface {
	List(ctx context.Context, limit int) ([]AppList, error)
	Create(ctx context.Context, cmd CreateCommand) error
	Update(ctx context.Context, cmd UpdateCommand) error
	Delete(ctx context.Context, id int64) error
}

// Repository 是应用列表服务依赖的仓储端口，由 app/repositories 基于 GORM Gen 实现。
//
// 语义与旧版 applistServices 一致：List 不排序只限条数；UpdateNonZero 只写非零值字段，
// id 为 0 时不加条件并因此报错；Delete 按主键删除，id 为 0 时同样报错，不存在的 id 不报错。
type Repository interface {
	List(ctx context.Context, limit int) ([]AppList, error)
	Insert(ctx context.Context, a AppList) error
	UpdateNonZero(ctx context.Context, a AppList) error
	Delete(ctx context.Context, id int64) error
}

// service 是应用列表 API 的实现；本用例没有额外业务规则，直接委托仓储。
type service struct {
	repo Repository
}

// NewService 创建应用列表服务。
func NewService(repo Repository) Service {
	return &service{repo: repo}
} // 创建应用列表服务

func (s *service) List(ctx context.Context, limit int) ([]AppList, error) {
	return s.repo.List(ctx, limit)
} // 查询应用列表

func (s *service) Create(ctx context.Context, cmd CreateCommand) error {
	return s.repo.Insert(ctx, AppList{Title: cmd.Title, Route: cmd.Route, BackgroundColor: cmd.BackgroundColor, Icon: cmd.Icon, Require: cmd.Require})
} // 创建应用列表项

func (s *service) Update(ctx context.Context, cmd UpdateCommand) error {
	return s.repo.UpdateNonZero(ctx, AppList(cmd))
} // 更新应用列表项的非零值字段

func (s *service) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
} // 按主键删除应用列表项
