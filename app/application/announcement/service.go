// Package announcement 定义公告用例的新应用 API：类型化的输入、结果与服务接口。
// 旧版 HTTP 协议由 app/compat/legacy 适配，本包不依赖 gin 或任何传输层类型。
package announcement

import (
	"context"
	"time"
)

// Announcement 是公告用例的结果，与持久化模型及旧版 JSON DTO 解耦。
type Announcement struct {
	ID          int
	Title       string
	Content     string
	PublishTime time.Time
}

// CreateCommand 是创建公告的输入。
type CreateCommand struct {
	Title   string
	Content string
}

// UpdateCommand 是更新公告的输入；零值字段的处理语义与旧版一致（由实现保证）。
type UpdateCommand struct {
	ID      int
	Title   string
	Content string
}

// Service 是公告的新应用 API。
//
// List 在没有数据时返回非 nil 的空切片，仅在出错时返回 nil，与旧版 GORM Find 行为一致。
type Service interface {
	List(ctx context.Context, limit int) ([]Announcement, error)
	Create(ctx context.Context, cmd CreateCommand) error
	Update(ctx context.Context, cmd UpdateCommand) error
	Delete(ctx context.Context, id int) error
}
