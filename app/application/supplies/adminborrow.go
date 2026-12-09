package supplies

import (
	"context"
	"errors"
	"time"

	"wejh-go/app/utils"
)

// 管理端借用流程中的业务错误，适配层映射为旧版 apiException（未列出的都映射为系统异常）。
var (
	ErrInvalidStatus    = errors.New("invalid choice/status")   // 系统异常
	ErrAlreadyRejected  = errors.New("record already rejected") // RecordAlreadyRejected
	ErrNotPending       = errors.New("record not pending")      // 系统异常
	ErrNotRejected      = errors.New("record not rejected")     // 系统异常
	ErrNotBorrowing     = errors.New("record not borrowing")    // NotBorrowingRecord
	ErrNotReturned      = errors.New("record not returned")     // 系统异常
	ErrIDCountMismatch  = errors.New("some records not found")  // 系统异常
	ErrApplyLookupError = errors.New("apply lookup failed")     // 旧版改为不带原错误的系统异常
)

// IsSuppliesAdminType 判断用户类型是否为管理员或学生事务大厅（旧版各管理端接口的鉴权）。
func IsSuppliesAdminType(userType int) bool {
	return userType == userTypeAdmin || userType == userTypeStudentAffairs
} // 物资管理端鉴权

// AdminRecordQuery 是管理端借用记录查询条件，取值与旧版 GetSuppliesRecordByAdminData 一致。
type AdminRecordQuery struct {
	PageNum, PageSize, Status, Choice, ID int
	Campus                                uint8
	StudentID, SuppliesName, Spec         string
}

// AdminRecord 是管理端借用记录列表的一项。
type AdminRecord struct {
	Joined BorrowRecord // 联表扫描结果：id、name、campus、organization 被物资表同名列覆盖（旧版行为）
	Real   BorrowRecord // 按其他字段重新查询到的借用记录（提供真实 id 与姓名）
	Supply Supply
}

// UpdateRecordCommand 是管理端修改借用记录的输入。
type UpdateRecordCommand struct {
	ID                                        int
	Name, Gender, College, Dormitory, Contact string
	SuppliesID                                int
	Count                                     uint
}

// AdminBorrowRepository 是管理端借用流程的仓储端口。
type AdminBorrowRepository interface {
	BorrowRepository
	// AdminRecordPage 执行旧版 GetRecordByAdmin 的联表查询（计数与分页共用同一条链，Contact 为密文）。
	AdminRecordPage(ctx context.Context, q AdminRecordQuery) ([]BorrowRecord, int64, error)
	// FirstBorrowByOthers 按学号、学院、物资、数量、校区、申请时间（非零值）取第一条记录。
	FirstBorrowByOthers(ctx context.Context, r BorrowRecord) (BorrowRecord, error)
	// BorrowsByIDs 对应 Where("id IN ?", ids).Find（不排序，Contact 为密文）。
	BorrowsByIDs(ctx context.Context, ids []int) ([]BorrowRecord, error)
	MarkBorrowed(ctx context.Context, id int, at time.Time) error
	MarkBorrowedMany(ctx context.Context, ids []int, at time.Time) error
	MarkReturned(ctx context.Context, id int, at time.Time) error
	MarkReturnedMany(ctx context.Context, ids []int, at time.Time) error
	SetStatus(ctx context.Context, id int, status int) error
	SetStatusMany(ctx context.Context, ids []int, status int) error
	// ResetToPending 把记录改回未审核并清空借出时间（ids 为 IN 条件，id 为结构体条件）。
	ResetToPending(ctx context.Context, id int) error
	ResetToPendingMany(ctx context.Context, ids []int) error
	// ResetToBorrowing 把记录改回借用中并清空归还时间。
	ResetToBorrowing(ctx context.Context, id int) error
	// Lend 执行 stock = stock - n, borrowed = borrowed + n（含已软删除）；GiveBack 相反。
	Lend(ctx context.Context, supplyID int, n uint) error
	GiveBack(ctx context.Context, supplyID int, n uint) error
	// UpdateBorrowNonZero 按主键写入非零值字段。
	UpdateBorrowNonZero(ctx context.Context, r BorrowRecord) error
}

// AdminBorrowService 是管理端借用记录的新应用 API。
type AdminBorrowService interface {
	Records(ctx context.Context, q AdminRecordQuery) ([]AdminRecord, int64, error)
	Check(ctx context.Context, id int, pass bool) error
	BatchCheck(ctx context.Context, ids []int, pass bool) error
	CancelReject(ctx context.Context, id int) error
	Return(ctx context.Context, id int, confirm bool) error
	BatchReturn(ctx context.Context, ids []int, confirm bool) error
	CancelReturn(ctx context.Context, id int) error
	Update(ctx context.Context, cmd UpdateRecordCommand) error
}

// adminBorrowService 是管理端借用 API 的实现，逐步对应旧版 suppliesServices 中的函数。
type adminBorrowService struct {
	repo AdminBorrowRepository
	key  KeyProvider
	now  func() time.Time
}

// NewAdminBorrowService 创建管理端借用服务。
func NewAdminBorrowService(repo AdminBorrowRepository, key KeyProvider) AdminBorrowService {
	return &adminBorrowService{repo: repo, key: key, now: time.Now}
} // 创建管理端借用服务

// validStatus 与旧版一致：choice 1 只允许 0/1/2，choice 2 只允许 0/3/4，choice 0 允许全部。
var validStatus = map[int][]int{1: {1, 2, 0}, 2: {3, 4, 0}, 0: {0, 1, 2, 3, 4}}

func (s *adminBorrowService) Records(ctx context.Context, q AdminRecordQuery) ([]AdminRecord, int64, error) {
	valid := false
	for _, st := range validStatus[q.Choice] {
		if q.Status == st {
			valid = true
			break
		}
	}
	if !valid {
		return nil, 0, ErrInvalidStatus
	}
	rows, total, err := s.repo.AdminRecordPage(ctx, q)
	if err != nil {
		return nil, 0, err
	}
	for i := range rows {
		rows[i].Contact = decryptContact(rows[i].Contact, s.key)
	}
	out := make([]AdminRecord, 0, len(rows))
	for _, r := range rows {
		supply, err := s.repo.FirstSupplyUnscoped(ctx, r.SuppliesID)
		if err != nil {
			return nil, 0, err
		}
		real, err := s.repo.FirstBorrowByOthers(ctx, r)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, AdminRecord{Joined: r, Real: real, Supply: supply})
	}
	return out, total, nil
} // 管理端借用记录列表

// lookup 与旧版 GetBorrowRecordByBorrowID 一致：取记录并解密联系方式。
func (s *adminBorrowService) lookup(ctx context.Context, id int) (BorrowRecord, error) {
	r, err := s.repo.FirstBorrow(ctx, id)
	if err != nil {
		return BorrowRecord{}, err
	}
	r.Contact = decryptContact(r.Contact, s.key)
	return r, nil
} // 取借用记录并解密

// lookupMany 与旧版 GetBorrowRecordsByBorrowIDs 一致，并校验数量（重复 id 也会导致数量不符）。
func (s *adminBorrowService) lookupMany(ctx context.Context, ids []int) ([]BorrowRecord, error) {
	records, err := s.repo.BorrowsByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i := range records {
		records[i].Contact = decryptContact(records[i].Contact, s.key)
	}
	if len(records) != len(ids) {
		return nil, ErrIDCountMismatch
	}
	return records, nil
} // 批量取借用记录并解密

// checkPending 校验待审批状态与（通过时）库存。
func (s *adminBorrowService) checkPending(ctx context.Context, r BorrowRecord, pass bool) error {
	if r.Status == 2 {
		return ErrAlreadyRejected
	}
	if r.Status != 1 {
		return ErrNotPending
	}
	if pass {
		supply, err := s.repo.FirstSupplyUnscoped(ctx, r.SuppliesID)
		if err != nil {
			return err
		}
		if supply.Stock < r.Count {
			return ErrStockNotEnough
		}
	}
	return nil
} // 校验可审批

func (s *adminBorrowService) Check(ctx context.Context, id int, pass bool) error {
	r, err := s.lookup(ctx, id)
	if err != nil {
		return err
	}
	if err := s.checkPending(ctx, r, pass); err != nil {
		return err
	}
	if !pass {
		return s.repo.SetStatus(ctx, id, 2)
	}
	if err := s.repo.MarkBorrowed(ctx, id, s.now()); err != nil {
		return err
	}
	return s.repo.Lend(ctx, r.SuppliesID, r.Count)
} // 单条审批

func (s *adminBorrowService) BatchCheck(ctx context.Context, ids []int, pass bool) error {
	records, err := s.lookupMany(ctx, ids)
	if err != nil {
		return err
	}
	for _, r := range records {
		if err := s.checkPending(ctx, r, pass); err != nil {
			return err
		}
	}
	if !pass {
		return s.repo.SetStatusMany(ctx, ids, 2)
	}
	if err := s.repo.MarkBorrowedMany(ctx, ids, s.now()); err != nil {
		return err
	}
	passed, err := s.repo.BorrowsByIDs(ctx, ids)
	if err != nil {
		return err
	}
	for _, r := range passed {
		if err := s.repo.Lend(ctx, r.SuppliesID, r.Count); err != nil {
			return err
		}
	}
	return nil
} // 批量审批

func (s *adminBorrowService) CancelReject(ctx context.Context, id int) error {
	r, err := s.lookup(ctx, id)
	if err != nil {
		return err
	}
	if r.Status != 2 {
		return ErrNotRejected
	}
	return s.repo.SetStatus(ctx, id, 1)
} // 取消驳回

func (s *adminBorrowService) Return(ctx context.Context, id int, confirm bool) error {
	r, err := s.lookup(ctx, id)
	if err != nil {
		return err
	}
	if r.Status != 3 {
		return ErrNotBorrowing
	}
	if confirm {
		if err := s.repo.MarkReturned(ctx, id, s.now()); err != nil {
			return err
		}
		supply, err := s.repo.FirstSupplyUnscoped(ctx, r.SuppliesID)
		if err != nil {
			return err
		}
		if supply.Kind == suppliesKind {
			return s.repo.GiveBack(ctx, r.SuppliesID, r.Count)
		}
		return nil
	}
	supply, err := s.repo.FirstSupplyUnscoped(ctx, r.SuppliesID)
	if err != nil {
		return err
	}
	if supply.Kind != suppliesKind {
		return s.repo.DeleteBorrow(ctx, id)
	}
	if err := s.repo.ResetToPending(ctx, id); err != nil {
		return err
	}
	return s.repo.GiveBack(ctx, r.SuppliesID, r.Count)
} // 归还清点（确认归还或取消借出）

func (s *adminBorrowService) BatchReturn(ctx context.Context, ids []int, confirm bool) error {
	records, err := s.lookupMany(ctx, ids)
	if err != nil {
		return err
	}
	for _, r := range records {
		if r.Status != 3 {
			return ErrNotBorrowing
		}
	}
	if confirm {
		if err := s.repo.MarkReturnedMany(ctx, ids, s.now()); err != nil {
			return err
		}
	}
	rows, err := s.repo.BorrowsByIDs(ctx, ids)
	if err != nil {
		return err
	}
	supplyList := make([]Supply, 0, len(rows))
	for _, r := range rows {
		supply, err := s.repo.FirstSupplyUnscoped(ctx, r.SuppliesID)
		if err != nil {
			return err
		}
		supplyList = append(supplyList, supply)
	}
	if confirm {
		for i, supply := range supplyList {
			if supply.Kind == suppliesKind {
				if err := s.repo.GiveBack(ctx, supply.ID, rows[i].Count); err != nil {
					return err
				}
			}
		}
		return nil
	}
	// 旧版 CancelBorrows：循环中不检查错误，只返回最后一次操作的错误；正装时把全部 ids 改回未审核。
	var last error
	for i, supply := range supplyList {
		if supply.Kind == suppliesKind {
			_ = s.repo.ResetToPendingMany(ctx, ids)
			last = s.repo.GiveBack(ctx, supply.ID, rows[i].Count)
		} else {
			last = s.repo.DeleteBorrow(ctx, rows[i].ID)
		}
	}
	return last
} // 批量归还清点

func (s *adminBorrowService) CancelReturn(ctx context.Context, id int) error {
	r, err := s.lookup(ctx, id)
	if err != nil {
		return err
	}
	if r.Status != 4 {
		return ErrNotReturned
	}
	if err := s.repo.ResetToBorrowing(ctx, id); err != nil {
		return err
	}
	supply, err := s.repo.FirstSupplyUnscoped(ctx, r.SuppliesID)
	if err != nil {
		return err
	}
	if supply.Kind == suppliesKind {
		return s.repo.Lend(ctx, r.SuppliesID, r.Count)
	}
	return nil
} // 取消确认归还

func (s *adminBorrowService) Update(ctx context.Context, cmd UpdateRecordCommand) error {
	r, err := s.lookup(ctx, cmd.ID)
	if err != nil {
		return err
	}
	if r.Status != 1 {
		return ErrNotPending
	}
	if r.SuppliesID != cmd.SuppliesID {
		existing, err := s.repo.FirstActiveBorrow(ctx, cmd.SuppliesID, r.StudentID)
		if err == nil {
			_ = decryptContact(existing.Contact, s.key)
			return ErrRecordExists
		}
		if !errors.Is(err, ErrNotFound) {
			return ErrApplyLookupError
		}
	}
	supply, err := s.repo.FirstSupplyUnscoped(ctx, cmd.SuppliesID)
	if err != nil {
		return err
	}
	if supply.Stock < cmd.Count {
		return ErrStockNotEnough
	}
	return s.repo.UpdateBorrowNonZero(ctx, BorrowRecord{ID: cmd.ID, Name: cmd.Name, Gender: cmd.Gender, College: cmd.College,
		Dormitory: cmd.Dormitory, Contact: utils.AesEncrypt(cmd.Contact, s.key()), SuppliesID: cmd.SuppliesID, Count: cmd.Count})
} // 管理端修改未审核记录
