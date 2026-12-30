package supplies

import (
	"context"
	"errors"
	"time"

	"wejh-go/app/utils"
)

// 借用流程中的业务错误，适配层分别映射为旧版的 apiException。
var (
	ErrPersonalInfoMissing = errors.New("personal info not filled") // PersonalInfoNotFill
	ErrStockNotEnough      = errors.New("stock not enough")         // StockNotEnough
	ErrRecordExists        = errors.New("borrow record exists")     // RecordAlreadyExisted
	ErrNotCancellable      = errors.New("record not cancellable")   // 旧版返回系统异常
)

// BorrowRepository 是用户借用流程的仓储端口（结构体条件：零值字段不作为条件）。
type BorrowRepository interface {
	// UserBorrows 对应旧版 GetBorrowRecord：status 为 1 时查询未审核或被驳回（apply_time 降序），
	// 否则查询该状态（borrow_time 升序、apply_time 降序）。
	UserBorrows(ctx context.Context, campus uint8, status int, studentID string) ([]BorrowRecord, error)
	// FirstSupplyUnscoped 按主键取物资，包含已软删除的记录；id 为 0 时不加条件。
	FirstSupplyUnscoped(ctx context.Context, id int) (Supply, error)
	// SuppliesByIDsUnscoped 一次取出多个物资（含已软删除），以主键为键；不存在的不在结果中。
	SuppliesByIDsUnscoped(ctx context.Context, ids []int) (map[int]Supply, error)
	// FirstActiveBorrow 取该学生对该物资未审核（1）或借用中（3）的第一条记录（Contact 为密文）；不存在时返回 ErrNotFound。
	FirstActiveBorrow(ctx context.Context, supplyID int, studentID string) (BorrowRecord, error)
	InsertBorrow(ctx context.Context, r BorrowRecord) error
	// FirstBorrow 按主键取借用记录（Contact 为密文）；id 为 0 时不加条件。
	FirstBorrow(ctx context.Context, id int) (BorrowRecord, error)
	DeleteBorrow(ctx context.Context, id int) error
}

// UserBorrow 是用户借用记录列表的一项（物资信息取自含软删除的物资表）。
type UserBorrow struct {
	Record BorrowRecord
	Supply Supply
}

// BorrowService 是用户借用的新应用 API。
type BorrowService interface {
	// ListForUser 查询借用记录及其物资；任一物资不存在则整体失败。
	ListForUser(ctx context.Context, campus uint8, status int, studentID string) ([]UserBorrow, error)
	// Applicant 取申请人的个人信息并解密联系方式；未填写时返回 ErrPersonalInfoMissing。
	Applicant(ctx context.Context, studentID string) (PersonalInfo, error)
	// Apply 校验库存与重复申请后创建未审核记录。
	Apply(ctx context.Context, applicant PersonalInfo, supplyID int, count uint) error
	// Cancel 只允许本人取消未审核的记录。
	Cancel(ctx context.Context, studentID string, borrowID int) error
}

// borrowService 是用户借用 API 的实现。
type borrowService struct {
	repo   BorrowRepository
	people PersonalInfoRepository
	key    KeyProvider
	now    func() time.Time
}

// supplyLookup 为一批借用记录提供物资：先用一次查询取出全部涉及的物资，避免逐条查询。
type supplyLookup struct {
	repo  BorrowRepository
	found map[int]Supply
}

func newSupplyLookup(ctx context.Context, repo BorrowRepository, records []BorrowRecord) *supplyLookup {
	seen := map[int]bool{}
	var ids []int
	for _, r := range records {
		if r.SuppliesID != 0 && !seen[r.SuppliesID] {
			seen[r.SuppliesID] = true
			ids = append(ids, r.SuppliesID)
		}
	}
	l := &supplyLookup{repo: repo}
	if len(ids) > 0 {
		l.found, _ = repo.SuppliesByIDsUnscoped(ctx, ids) // 出错时由 get 逐条查询并在原来的位置返回错误
	}
	return l
} // 批量预取物资

// get 返回物资；没有预取到的（id 为 0，或物资已被硬删除）按单条查询处理，结果与错误和旧版逐条查询相同。
func (l *supplyLookup) get(ctx context.Context, id int) (Supply, error) {
	if s, ok := l.found[id]; ok {
		return s, nil
	}
	return l.repo.FirstSupplyUnscoped(ctx, id)
} // 取一个物资

// NewBorrowService 创建用户借用服务。
func NewBorrowService(repo BorrowRepository, people PersonalInfoRepository, key KeyProvider) BorrowService {
	return &borrowService{repo: repo, people: people, key: key, now: time.Now}
} // 创建用户借用服务

func (s *borrowService) ListForUser(ctx context.Context, campus uint8, status int, studentID string) ([]UserBorrow, error) {
	records, err := s.repo.UserBorrows(ctx, campus, status, studentID)
	if err != nil {
		return nil, err
	}
	lookup := newSupplyLookup(ctx, s.repo, records)
	out := make([]UserBorrow, 0, len(records))
	for _, r := range records {
		supply, err := lookup.get(ctx, r.SuppliesID)
		if err != nil {
			return nil, err
		}
		out = append(out, UserBorrow{Record: r, Supply: supply})
	}
	return out, nil
} // 用户借用记录列表

func (s *borrowService) Applicant(ctx context.Context, studentID string) (PersonalInfo, error) {
	info, err := s.people.FirstPersonalInfo(ctx, studentID)
	if errors.Is(err, ErrNotFound) {
		return PersonalInfo{}, ErrPersonalInfoMissing
	}
	if err != nil {
		return PersonalInfo{}, err
	}
	info.Contact = utils.AesDecrypt(info.Contact, s.key(ctx))
	return info, nil
} // 取申请人信息

func (s *borrowService) Apply(ctx context.Context, applicant PersonalInfo, supplyID int, count uint) error {
	supply, err := s.repo.FirstSupplyUnscoped(ctx, supplyID)
	if err != nil {
		return err
	}
	if count > supply.Stock {
		return ErrStockNotEnough
	}
	existing, err := s.repo.FirstActiveBorrow(ctx, supplyID, applicant.StudentID)
	if err == nil {
		_ = decryptContact(ctx, existing.Contact, s.key) // 旧版查询成功时会解密
		return ErrRecordExists
	}
	if !errors.Is(err, ErrNotFound) {
		return err
	}
	return s.repo.InsertBorrow(ctx, BorrowRecord{
		Name: applicant.Name, Gender: applicant.Gender, StudentID: applicant.StudentID, College: applicant.College,
		Dormitory: applicant.Dormitory, Contact: utils.AesEncrypt(applicant.Contact, s.key(ctx)), Campus: supply.Campus,
		SuppliesID: supplyID, Count: count, Organization: supply.Organization, Status: 1, ApplyTime: s.now(),
	})
} // 申请借用

func (s *borrowService) Cancel(ctx context.Context, studentID string, borrowID int) error {
	r, err := s.repo.FirstBorrow(ctx, borrowID)
	if err != nil {
		return err
	}
	_ = decryptContact(ctx, r.Contact, s.key) // 旧版 GetBorrowRecordByBorrowID 会解密
	if r.StudentID != studentID || r.Status != 1 {
		return ErrNotCancellable
	}
	return s.repo.DeleteBorrow(ctx, borrowID)
} // 取消未审核的借用
