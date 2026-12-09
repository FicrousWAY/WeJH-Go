// Package customizehome 定义自定义首页用例的新应用 API、业务规则与仓储端口。
// 首页内容以 ";" 连接的字符串存储；旧版 HTTP 协议由 app/compat/legacy 适配。
package customizehome

import (
	"context"
	"errors"
	"strings"
)

// ErrNotFound 表示该用户还没有自定义首页记录。
var ErrNotFound = errors.New("customize home not found")

// Record 是仓储读写的自定义首页记录。
type Record struct {
	ID       int64
	Username string
	Content  string
}

// Repository 是自定义首页服务依赖的仓储端口。
//
// 语义与旧版 customizeHomeServices 一致：FirstByUsername 按主键升序取第一条，username 为空时不加条件；
// 找不到时返回 ErrNotFound。UpdateNonZero 只写入非零值字段（空内容不会清空旧内容）。
type Repository interface {
	FirstByUsername(ctx context.Context, username string) (Record, error)
	Insert(ctx context.Context, r Record) error
	UpdateNonZero(ctx context.Context, r Record) error
}

// Service 是自定义首页的新应用 API。
type Service interface {
	// Get 返回按 ";" 拆分后的首页项；没有记录时返回 ErrNotFound（旧版映射为系统异常）。
	Get(ctx context.Context, username string) ([]string, error)
	// Save 用 ";" 连接首页项；没有记录时创建，否则只更新非零值字段。
	Save(ctx context.Context, username string, items []string) error
}

// service 是自定义首页 API 的实现。
type service struct {
	repo Repository
}

// NewService 创建自定义首页服务。
func NewService(repo Repository) Service {
	return &service{repo: repo}
} // 创建自定义首页服务

func (s *service) Get(ctx context.Context, username string) ([]string, error) {
	r, err := s.repo.FirstByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	return strings.Split(r.Content, ";"), nil // 空内容拆分为 [""]，与旧版一致
} // 查询并拆分首页项

func (s *service) Save(ctx context.Context, username string, items []string) error {
	content := strings.Join(items, ";")
	r, err := s.repo.FirstByUsername(ctx, username)
	if errors.Is(err, ErrNotFound) {
		return s.repo.Insert(ctx, Record{Username: username, Content: content})
	}
	if err != nil {
		return err
	}
	return s.repo.UpdateNonZero(ctx, Record{ID: r.ID, Username: username, Content: content})
} // 创建或更新首页内容
