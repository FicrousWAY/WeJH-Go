// Package supplies 定义物资借用（问答、个人信息、物资、借用记录）用例的新应用 API、业务规则与仓储端口；
// 旧版 HTTP 协议由 app/compat/legacy 适配。
package supplies

import (
	"context"
	"errors"
	"time"
)

// ErrNotOwner 表示当前管理员不是发布方，也不是超级管理员。
var ErrNotOwner = errors.New("not the owner")

// ErrNoIdentity 表示当前用户既不是学生事务大厅也不是管理员（旧版写入系统异常并返回 nil 身份）。
var ErrNoIdentity = errors.New("no supplies identity")

// 身份名称，取值与旧版 suppliesController.getIdentity 相同。
const (
	IdentityStudentAffairs = "学生事务大厅"
	IdentityAdmin          = "Admin"
	userTypeAdmin          = 3 // 旧版 models.Admin
	userTypeStudentAffairs = 4 // 旧版 models.StudentAffairsCenter
)

// IdentityOf 由用户类型得出物资管理身份；其他类型返回 ErrNoIdentity。
func IdentityOf(userType int) (string, error) {
	switch userType {
	case userTypeStudentAffairs:
		return IdentityStudentAffairs, nil
	case userTypeAdmin:
		return IdentityAdmin, nil
	}
	return "", ErrNoIdentity
} // 计算物资管理身份

// QA 是一条物资问答；PublishTime 为 NULL 时为零值时间。
type QA struct {
	ID          int
	Title       string
	Content     string
	PublishTime time.Time
	Publisher   string
}

// QARepository 是问答的仓储端口（语义见各方法实现注释）。
type QARepository interface {
	InsertQA(ctx context.Context, qa QA) error
	// QAsByPublisher 对应 Where("publisher = ?", p).Find：空发布方也作为条件，不排序。
	QAsByPublisher(ctx context.Context, publisher string) ([]QA, error)
	// AllQAsByPublisherOrder 对应 Order("publisher").Find。
	AllQAsByPublisherOrder(ctx context.Context) ([]QA, error)
	// FirstQA 对应 Where(&QA{ID: id}).First：id 为 0 时不加条件。
	FirstQA(ctx context.Context, id int) (QA, error)
	// UpdateQANonZero 按主键写入非零值字段（旧版 Model(&qa).Updates(qa)）。
	UpdateQANonZero(ctx context.Context, qa QA) error
	DeleteQA(ctx context.Context, id int) error
}

// QAService 是物资问答的新应用 API。identity 为指针：与旧版一致，在查询之后、比较时才解引用。
type QAService interface {
	Create(ctx context.Context, identity string, title, content string) error
	ListByPublisher(ctx context.Context, publisher string) ([]QA, error)
	ListForAdmin(ctx context.Context, identity string) ([]QA, error)
	Update(ctx context.Context, identity *string, id int, title, content string) error
	Delete(ctx context.Context, identity *string, id int) error
}

// qaService 是问答 API 的实现。
type qaService struct {
	repo QARepository
	now  func() time.Time
}

// NewQAService 创建问答服务。
func NewQAService(repo QARepository) QAService {
	return &qaService{repo: repo, now: time.Now}
} // 创建问答服务

func (s *qaService) Create(ctx context.Context, identity string, title, content string) error {
	return s.repo.InsertQA(ctx, QA{Title: title, Content: content, PublishTime: s.now(), Publisher: identity})
} // 发布问答

func (s *qaService) ListByPublisher(ctx context.Context, publisher string) ([]QA, error) {
	return s.repo.QAsByPublisher(ctx, publisher)
} // 按发布方查询问答

func (s *qaService) ListForAdmin(ctx context.Context, identity string) ([]QA, error) {
	if identity == IdentityAdmin {
		return s.repo.AllQAsByPublisherOrder(ctx)
	}
	return s.repo.QAsByPublisher(ctx, identity)
} // 管理端问答列表

// authorize 取问答并校验发布方（发布方本人或超级管理员）。
func (s *qaService) authorize(ctx context.Context, identity *string, id int) error {
	qa, err := s.repo.FirstQA(ctx, id)
	if err != nil {
		return err
	}
	if qa.Publisher != *identity && *identity != IdentityAdmin {
		return ErrNotOwner
	}
	return nil
} // 校验问答归属

func (s *qaService) Update(ctx context.Context, identity *string, id int, title, content string) error {
	if err := s.authorize(ctx, identity, id); err != nil {
		return err
	}
	return s.repo.UpdateQANonZero(ctx, QA{ID: id, Title: title, Content: content, PublishTime: s.now()})
} // 更新问答（刷新发布时间）

func (s *qaService) Delete(ctx context.Context, identity *string, id int) error {
	if err := s.authorize(ctx, identity, id); err != nil {
		return err
	}
	return s.repo.DeleteQA(ctx, id)
} // 删除问答
