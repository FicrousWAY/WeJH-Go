package supplies

import (
	"context"
	"errors"
	"time"

	"wejh-go/app/utils"
)

// ErrNotSuppliesAdmin 表示身份既不是学生事务大厅也不是管理员（旧版 apiException.NotAdmin）。
var ErrNotSuppliesAdmin = errors.New("not a supplies admin")

// suppliesKind 是旧版唯一使用的物资种类。
const suppliesKind = "正装"

// Supply 是一条物资规格记录；Deleted 表示已软删除（deleted_at 非空）。
type Supply struct {
	ID           int
	Name         string
	Kind         string
	Spec         string
	Campus       uint8
	Organization string
	Stock        uint
	Borrowed     uint
	Img          string
	Deleted      bool
}

// BorrowRecord 是一条借用记录（Contact 为库中密文或解密后的明文，见各方法说明）；NULL 时间读作零值。
type BorrowRecord struct {
	ID           int
	Name         string
	Gender       string
	StudentID    string
	College      string
	Dormitory    string
	Contact      string
	Campus       uint8
	SuppliesID   int
	Count        uint
	Organization string
	ApplyTime    time.Time
	BorrowTime   time.Time
	ReturnTime   time.Time
	Status       int // 1 未审核 2 被驳回 3 借用中 4 已归还
}

// SpecInput 是新增或修改物资时的一个规格。
type SpecInput struct {
	ID    int
	Spec  string
	Stock uint
}

// SupplyRepository 是物资的仓储端口。条件均为旧版结构体条件：零值字段不作为条件。
// 除 Unscoped 标注外，查询与更新都带软删除条件 deleted_at IS NULL。
type SupplyRepository interface {
	// ListSupplies 查询种类为正装、校区与组织（非空时）匹配的物资，不排序；unscoped 时包含已软删除的记录。
	ListSupplies(ctx context.Context, campus uint8, organization string, unscoped bool) ([]Supply, error)
	InsertSupply(ctx context.Context, s Supply) error
	// SupplyExists 按名称、种类、规格、组织、校区查询是否存在。
	SupplyExists(ctx context.Context, name, kind, spec, organization string, campus uint8) (bool, error)
	// NoOtherSupply 按名称、种类、组织、校区查询，除 id 以外没有其他记录时返回 true（旧版 CheckSuppliesToRemoveImg）。
	NoOtherSupply(ctx context.Context, id int, name, kind, organization string, campus uint8) (bool, error)
	// LastSupplyID 按条件取 id 最大的记录的 id。
	LastSupplyID(ctx context.Context, campus uint8, organization, kind, name, spec string) (int, error)
	// AddStock 执行 stock = stock + n。
	AddStock(ctx context.Context, id int, n uint) error
	// FirstSupply 按主键取记录；id 为 0 时不加条件。
	FirstSupply(ctx context.Context, id int) (Supply, error)
	// UpdateSupplyColumns 写入 name、spec、campus、stock、img 并把 deleted_at 置空（旧版 Select("*") 的效果）。
	UpdateSupplyColumns(ctx context.Context, id int, s Supply) error
	SoftDeleteSupply(ctx context.Context, id int) error
	HardDeleteSupply(ctx context.Context, id int) error

	// FirstBorrowBySupply 取该物资的第一条借用记录（Contact 为密文）；不存在时返回 ErrNotFound。supplyID 为 0 时不加条件。
	FirstBorrowBySupply(ctx context.Context, supplyID int) (BorrowRecord, error)
	// BorrowsBySupply 查询该物资的全部借用记录（不排序）。
	BorrowsBySupply(ctx context.Context, supplyID int) ([]BorrowRecord, error)
	DeleteBorrow(ctx context.Context, id int) error
}

// SupplyService 是物资的新应用 API。
type SupplyService interface {
	ListForUser(ctx context.Context, campus uint8) ([]Supply, error)
	ListForAdmin(ctx context.Context, identity string, campus uint8) ([]Supply, error)
	// Insert 为每个规格插入一条记录；img 在每次插入前调用（旧版在此处做类型断言）。
	Insert(ctx context.Context, identity, name string, campus uint8, specs []SpecInput, img func() string) error
	// Update 逐个处理规格：无 id 的规格不存在则新建（调用 imgRequired），存在则累加库存；
	// 有 id 的规格先删除不再使用的旧图片再覆盖写入（调用 imgOptional）。出错时已处理的规格保持写入。
	Update(ctx context.Context, identity, name string, campus uint8, specs []SpecInput, imgRequired, imgOptional func() string) error
	Delete(ctx context.Context, identity string, id int) error
}

// supplyService 是物资 API 的实现。
type supplyService struct {
	repo   SupplyRepository
	remove func(url string)
	key    KeyProvider
}

// NewSupplyService 创建物资服务；remove 删除图片文件，key 用于借用记录联系方式的解密（旧版副作用）。
func NewSupplyService(repo SupplyRepository, remove func(url string), key KeyProvider) SupplyService {
	return &supplyService{repo: repo, remove: remove, key: key}
} // 创建物资服务

func (s *supplyService) ListForUser(ctx context.Context, campus uint8) ([]Supply, error) {
	return s.repo.ListSupplies(ctx, campus, "", false)
} // 用户物资列表

func (s *supplyService) ListForAdmin(ctx context.Context, identity string, campus uint8) ([]Supply, error) {
	switch identity {
	case IdentityStudentAffairs:
		return s.repo.ListSupplies(ctx, campus, identity, false)
	case IdentityAdmin:
		return s.repo.ListSupplies(ctx, campus, "", true)
	}
	return nil, ErrNotSuppliesAdmin
} // 管理端物资列表

func (s *supplyService) Insert(ctx context.Context, identity, name string, campus uint8, specs []SpecInput, img func() string) error {
	for _, spec := range specs {
		rec := Supply{Name: name, Kind: suppliesKind, Campus: campus, Organization: identity, Spec: spec.Spec, Stock: spec.Stock, Img: img()}
		if err := s.repo.InsertSupply(ctx, rec); err != nil {
			return err
		}
	}
	return nil
} // 新增物资规格

func (s *supplyService) Update(ctx context.Context, identity, name string, campus uint8, specs []SpecInput, imgRequired, imgOptional func() string) error {
	for _, spec := range specs {
		if spec.ID == 0 {
			exists, err := s.repo.SupplyExists(ctx, name, suppliesKind, spec.Spec, identity, campus)
			if err != nil {
				return err
			}
			if !exists {
				rec := Supply{Name: name, Kind: suppliesKind, Campus: campus, Organization: identity, Spec: spec.Spec, Stock: spec.Stock, Img: imgRequired()}
				if err := s.repo.InsertSupply(ctx, rec); err != nil {
					return err
				}
				continue
			}
			id, err := s.repo.LastSupplyID(ctx, campus, identity, suppliesKind, name, spec.Spec)
			if err != nil {
				return err
			}
			if err := s.repo.AddStock(ctx, id, spec.Stock); err != nil {
				return err
			}
			continue
		}
		old, err := s.repo.FirstSupply(ctx, spec.ID)
		if err != nil {
			return err
		}
		img := imgOptional()
		if old.Img != "" && old.Img != img {
			s.remove(old.Img)
		}
		if err := s.repo.UpdateSupplyColumns(ctx, spec.ID, Supply{Name: name, Campus: campus, Spec: spec.Spec, Stock: spec.Stock, Img: img}); err != nil {
			return err
		}
	}
	return nil
} // 修改物资规格

func (s *supplyService) Delete(ctx context.Context, identity string, id int) error {
	supply, err := s.repo.FirstSupply(ctx, id)
	if err != nil {
		return err
	}
	onlyOne, err := s.repo.NoOtherSupply(ctx, id, supply.Name, supply.Kind, identity, supply.Campus)
	if err != nil {
		return err
	}
	if onlyOne { // 同名物资没有其他规格，且没有借用历史时才删除图片
		records, err := s.repo.BorrowsBySupply(ctx, id)
		if err != nil {
			return err
		}
		if !hasBorrowHistory(records) {
			s.remove(supply.Img)
		}
	}
	first, err := s.repo.FirstBorrowBySupply(ctx, id)
	if errors.Is(err, ErrNotFound) {
		return s.repo.HardDeleteSupply(ctx, supply.ID)
	}
	if err != nil {
		return err
	}
	_ = decryptContact(first.Contact, s.key) // 旧版 GetBorrowRecordBySuppliesID 会解密（读取密钥，空密文 panic）
	records, err := s.repo.BorrowsBySupply(ctx, id)
	if err != nil {
		return err
	}
	if hasBorrowHistory(records) {
		err = s.repo.SoftDeleteSupply(ctx, supply.ID)
	} else {
		err = s.repo.HardDeleteSupply(ctx, supply.ID)
	}
	if err != nil {
		return err
	}
	for _, r := range records {
		if r.Status == 1 || r.Status == 2 {
			if err := s.repo.DeleteBorrow(ctx, r.ID); err != nil {
				return err
			}
		}
	}
	return nil
} // 删除物资：有借用中或已归还记录时软删除，否则硬删除；同时删除未审核与被驳回的借用记录

// decryptContact 与旧版 aesDecryptContact 一致：读取密钥并解密（空密文 panic）。
func decryptContact(cipher string, key KeyProvider) string {
	return utils.AesDecrypt(cipher, key())
} // 解密借用记录联系方式

// hasBorrowHistory 判断是否有借用中（3）或已归还（4）的记录。
func hasBorrowHistory(records []BorrowRecord) bool {
	for _, r := range records {
		if r.Status == 3 || r.Status == 4 {
			return true
		}
	}
	return false
} // 是否有借用历史
