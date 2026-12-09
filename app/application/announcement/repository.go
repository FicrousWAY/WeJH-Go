package announcement

import (
	"context"
	"time"
)

// Record 是公告仓储读写的持久化无关结构；PublishTime 为 nil 表示数据库中的 NULL。
type Record struct {
	ID          int
	Title       string
	Content     string
	PublishTime *time.Time
}

// Repository 是公告服务依赖的仓储端口，由 app/repositories 基于 GORM Gen 实现。
//
// 语义与旧版 announcementServices 一致：
//   - List 不排序，只限制条数；无数据时返回非 nil 空切片。
//   - Update 只写入非零值字段（旧版结构体 Updates 语义）；id 为 0 时与旧版一样因缺少 WHERE 条件而报错。
//   - Delete 按主键删除；id 为 0 时同样报错，不存在的 id 不报错。
type Repository interface {
	List(ctx context.Context, limit int) ([]Record, error)
	Insert(ctx context.Context, r Record) error
	UpdateNonZero(ctx context.Context, id int, title, content string) error
	Delete(ctx context.Context, id int) error
}
