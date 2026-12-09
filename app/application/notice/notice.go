// Package notice 定义 For You 通知用例的新应用 API、业务规则与仓储端口；旧版 HTTP 协议由 app/compat/legacy 适配。
package notice

import (
	"context"
	"errors"
	"time"
)

// ErrNotPublisher 表示当前管理员不是该通知的发布者（旧版 apiException.NotAdmin）。
var ErrNotPublisher = errors.New("not the publisher")

// 发布者名称，取值与旧版 noticeController.getPublisher 相同。
const (
	PublisherForU  = `"For You" 工程`
	PublisherAdmin = "Admin"
	adminUserType  = 3 // 旧版 models.Admin
)

// Notice 是一条通知；PublishTime 为 NULL 时为零值时间（与旧版非指针模型一致）。
type Notice struct {
	ID          int
	Title       string
	PublishTime time.Time
	Img1        string
	Img2        string
	Img3        string
	Publisher   string
	Content     string
}

// Repository 是通知服务依赖的仓储端口。
//
// 语义与旧版 noticeServices 一致：列表按 publish_time 降序；FirstByID 与 UpdateTitleContent 在 id 为 0 时不加条件
// （前者取主键最小的通知，后者因缺少 WHERE 条件报错）；UpdateTitleContent 无论是否零值都写入两列。
type Repository interface {
	Insert(ctx context.Context, n Notice) error
	FirstByID(ctx context.Context, id int) (Notice, error)
	UpdateTitleContent(ctx context.Context, id int, title, content string) error
	DeleteByID(ctx context.Context, id int) error
	ListAll(ctx context.Context) ([]Notice, error)
	// ListByPublisher 以非空发布者为条件（空发布者不加条件）。
	ListByPublisher(ctx context.Context, publisher string) ([]Notice, error)
}

// ImageRemover 删除通知图片文件（旧版：去掉 webp URL 前缀后 os.Remove("./img/"+name)，忽略错误）。
type ImageRemover func(url string)

// Service 是通知的新应用 API。
type Service interface {
	// PublisherOf 由用户名与用户类型得出发布者名称（For You 账号、管理员，其他为空）。
	PublisherOf(username string, userType int) string
	Create(ctx context.Context, publisher, title, content, img1, img2, img3 string) error
	// Update 与 Delete 的 publisher 为指针：与旧版一致，先按 id 查询，比较发布者时才解引用（nil 时 panic）。
	Update(ctx context.Context, publisher *string, id int, title, content string) error
	Delete(ctx context.Context, publisher *string, id int) error
	ListForAdmin(ctx context.Context, publisher string) ([]Notice, error)
	ListAll(ctx context.Context) ([]Notice, error)
}

// service 是通知 API 的实现。
type service struct {
	repo   Repository
	remove ImageRemover
	now    func() time.Time
}

// NewService 创建通知服务。
func NewService(repo Repository, remove ImageRemover) Service {
	return &service{repo: repo, remove: remove, now: time.Now}
} // 创建通知服务

func (s *service) PublisherOf(username string, userType int) string {
	if username == "zhforu" || username == "pfforu" || username == "mgsforu" {
		return PublisherForU
	}
	if userType == adminUserType {
		return PublisherAdmin
	}
	return ""
} // 计算发布者名称

func (s *service) Create(ctx context.Context, publisher, title, content, img1, img2, img3 string) error {
	return s.repo.Insert(ctx, Notice{Title: title, PublishTime: s.now(), Publisher: publisher, Content: content, Img1: img1, Img2: img2, Img3: img3})
} // 发布通知

func (s *service) Update(ctx context.Context, publisher *string, id int, title, content string) error {
	n, err := s.repo.FirstByID(ctx, id)
	if err != nil {
		return err
	}
	if *publisher != n.Publisher {
		return ErrNotPublisher
	}
	return s.repo.UpdateTitleContent(ctx, id, title, content)
} // 发布者更新通知标题与内容

func (s *service) Delete(ctx context.Context, publisher *string, id int) error {
	n, err := s.repo.FirstByID(ctx, id)
	if err != nil {
		return err
	}
	if *publisher != n.Publisher {
		return ErrNotPublisher
	}
	_ = s.repo.DeleteByID(ctx, id) // 旧版忽略删除错误，仍删除图片并返回成功
	s.remove(n.Img1)
	s.remove(n.Img2)
	s.remove(n.Img3)
	return nil
} // 发布者删除通知及其图片

func (s *service) ListForAdmin(ctx context.Context, publisher string) ([]Notice, error) {
	if publisher == PublisherAdmin {
		return s.repo.ListAll(ctx)
	}
	return s.repo.ListByPublisher(ctx, publisher)
} // 管理端通知列表

func (s *service) ListAll(ctx context.Context) ([]Notice, error) {
	return s.repo.ListAll(ctx)
} // 全部通知
