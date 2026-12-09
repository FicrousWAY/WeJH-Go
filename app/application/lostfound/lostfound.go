// Package lostfound 定义失物招领用例的新应用 API、业务规则与仓储端口；旧版 HTTP 协议由 app/compat/legacy 适配。
package lostfound

import (
	"context"
	"errors"
	"time"
)

// ErrNotPublisher 表示当前管理员既不是发布者也不是超级管理员（旧版 apiException.NotAdmin）。
var ErrNotPublisher = errors.New("not the publisher")

// PublisherAdmin 是超级管理员的发布者名称。
const PublisherAdmin = "Admin"

const adminUserType = 3 // 旧版 models.Admin

// Record 是一条失物招领记录；字段与旧版 models.LostAndFoundRecord 一致，NULL 时间读作零值。
type Record struct {
	ID               int
	Type             bool // true 失物，false 寻物
	Campus           string
	Kind             string
	PublishTime      time.Time
	IsProcessed      bool
	Img1             string
	Img2             string
	Img3             string
	Publisher        string
	ItemName         string
	LostOrFoundPlace string
	LostOrFoundTime  string
	PickupPlace      string
	Contact          string
	Introduction     string
}

// Kind 是失物类别。
type Kind struct {
	ID       int
	KindName string
}

// Filter 是列表与计数条件：Campus、Kind、Publisher 非空时才作为条件（旧版结构体条件），
// Type 非 nil 时按 type = 值过滤（旧版 map 条件，false 也生效）；总是排除 is_processed = true。
type Filter struct {
	Campus    string
	Kind      string
	Publisher string
	Type      *bool
}

// Repository 是失物招领服务依赖的仓储端口。
type Repository interface {
	// List 按 publish_time 降序分页（Limit(pageSize).Offset((pageNum-1)*pageSize)，交给 GORM 原样处理）。
	List(ctx context.Context, f Filter, pageNum, pageSize int) ([]Record, error)
	Count(ctx context.Context, f Filter) (int64, error)
	Kinds(ctx context.Context) ([]Kind, error)
	// FirstByID 按主键取记录；id 为 0 时不加条件，取主键最小的记录。
	FirstByID(ctx context.Context, id int) (Record, error)
	Insert(ctx context.Context, r Record) error
	// UpdateEditable 写入 id、type、publish_time、publisher 以外的全部列（含零值）；id 为 0 时因缺少 WHERE 报错。
	UpdateEditable(ctx context.Context, id int, r Record) error
}

// ImageRemover 删除图片文件（与通知相同的旧版规则）。
type ImageRemover func(url string)

// Images 是更新请求中的三张图片。
type Images struct{ Img1, Img2, Img3 string }

// Service 是失物招领的新应用 API。
type Service interface {
	PublisherOf(username string, userType int) string
	PublicList(ctx context.Context, campus, kind, lostOrFound string, pageNum, pageSize int) ([]Record, int64, error)
	AdminList(ctx context.Context, publisher, lostOrFound string, pageNum, pageSize int) ([]Record, int64, error)
	Kinds(ctx context.Context) ([]Kind, error)
	Create(ctx context.Context, publisher string, r Record) error
	// Authorize 取记录并校验发布者（发布者本人或超级管理员）；publisher 在查询之后才解引用，与旧版一致。
	Authorize(ctx context.Context, publisher *string, id int) (Record, error)
	// Update 删除不再使用的旧图片后写入可编辑字段；edit 中的 Type、PublishTime、Publisher 不会写入。
	Update(ctx context.Context, old Record, id int, edit Record) error
	// Delete 校验后把记录标记为已处理、清空图片，再删除三张旧图片。
	Delete(ctx context.Context, publisher *string, id int) error
}

// service 是失物招领 API 的实现。
type service struct {
	repo   Repository
	remove ImageRemover
	now    func() time.Time
}

// NewService 创建失物招领服务。
func NewService(repo Repository, remove ImageRemover) Service {
	return &service{repo: repo, remove: remove, now: time.Now}
} // 创建失物招领服务

func (s *service) PublisherOf(username string, userType int) string {
	switch username {
	case "zhforu":
		return "“For You”工程 朝晖校区"
	case "pfforu":
		return "“For You”工程 屏峰校区"
	case "mgsforu":
		return "“For You”工程 莫干山校区"
	case "zhstuac":
		return "朝晖学生事务大厅"
	case "pfstuac":
		return "屏峰学生事务大厅"
	case "mgsstuac":
		return "莫干山学生事务大厅"
	}
	if userType == adminUserType {
		return PublisherAdmin
	}
	return ""
} // 计算发布者名称

// lostType 与旧版一致：空为 2（不限），"失物" 为 1，"寻物" 为 0，其他值也为 0。
func lostType(lostOrFound string) int {
	switch lostOrFound {
	case "":
		return 2
	case "失物":
		return 1
	}
	return 0
} // 解析失物/寻物类型

func (s *service) PublicList(ctx context.Context, campus, kind, lostOrFound string, pageNum, pageSize int) ([]Record, int64, error) {
	f := Filter{Campus: campus, Kind: kind}
	if t := lostType(lostOrFound); t != 2 {
		b := t == 1
		f.Type = &b
	}
	return s.listAndCount(ctx, f, pageNum, pageSize)
} // 公开列表

func (s *service) AdminList(ctx context.Context, publisher, lostOrFound string, pageNum, pageSize int) ([]Record, int64, error) {
	b := lostType(lostOrFound) == 1 // 旧版管理端总是按 type 过滤：不限（2）也按 false 处理
	f := Filter{Type: &b}
	if publisher != PublisherAdmin {
		f.Publisher = publisher
	}
	return s.listAndCount(ctx, f, pageNum, pageSize)
} // 管理端列表

func (s *service) listAndCount(ctx context.Context, f Filter, pageNum, pageSize int) ([]Record, int64, error) {
	list, err := s.repo.List(ctx, f, pageNum, pageSize)
	if err != nil {
		return nil, 0, err
	}
	total, err := s.repo.Count(ctx, f)
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
} // 先分页查询再计数

func (s *service) Kinds(ctx context.Context) ([]Kind, error) {
	return s.repo.Kinds(ctx)
} // 失物类别

func (s *service) Create(ctx context.Context, publisher string, r Record) error {
	r.ID = 0
	r.PublishTime = s.now()
	r.IsProcessed = false
	r.Publisher = publisher
	return s.repo.Insert(ctx, r)
} // 发布记录

func (s *service) Authorize(ctx context.Context, publisher *string, id int) (Record, error) {
	r, err := s.repo.FirstByID(ctx, id)
	if err != nil {
		return Record{}, err
	}
	if *publisher != r.Publisher && *publisher != PublisherAdmin {
		return Record{}, ErrNotPublisher
	}
	return r, nil
} // 取记录并校验发布者

func (s *service) Update(ctx context.Context, old Record, id int, edit Record) error {
	// 旧版调用 RemoveImg(record, img2, img2, img3)：第一张新图片没有参与比较，这里保持不变。
	s.removeUnused(old, edit.Img2, edit.Img2, edit.Img3)
	edit.IsProcessed = false
	return s.repo.UpdateEditable(ctx, id, edit)
} // 更新记录

// removeUnused 与旧版 RemoveImg 一致：旧图片非空且不在给定的三个值中时删除。
func (s *service) removeUnused(old Record, a, b, c string) {
	for _, img := range []string{old.Img1, old.Img2, old.Img3} {
		if img != "" && img != a && img != b && img != c {
			s.remove(img)
		}
	}
} // 删除不再使用的旧图片

func (s *service) Delete(ctx context.Context, publisher *string, id int) error {
	r, err := s.Authorize(ctx, publisher, id)
	if err != nil {
		return err
	}
	processed := Record{Campus: r.Campus, Kind: r.Kind, IsProcessed: true, ItemName: r.ItemName, LostOrFoundPlace: r.LostOrFoundPlace,
		LostOrFoundTime: r.LostOrFoundTime, PickupPlace: r.PickupPlace, Contact: r.Contact, Introduction: r.Introduction} // 图片列写为空
	if err := s.repo.UpdateEditable(ctx, id, processed); err != nil {
		return err
	}
	s.remove(r.Img1)
	s.remove(r.Img2)
	s.remove(r.Img3)
	return nil
} // 标记已处理并删除图片
