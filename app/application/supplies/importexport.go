package supplies

import (
	"context"
	"errors"
	"time"

	"wejh-go/app/utils"
)

// ErrFormalSupplyMissing 表示导入正装时找不到对应物资（旧版返回不带原错误的系统异常）。
var ErrFormalSupplyMissing = errors.New("formal supply missing")

// ImportCommand 是管理端导入一条借用记录的输入，取值与旧版 SuppliesRecordForm 一致。
type ImportCommand struct {
	StudentID, Name, Gender, College, Dormitory, Contact string
	Kind, SuppliesName, Spec                             string
	Campus                                               uint8
	Count                                                uint
}

// ExportRow 是导出表中的一行（联系方式已解密，物资取自含软删除的物资表）。
type ExportRow struct {
	Record BorrowRecord
	Supply Supply
}

// ImportExportRepository 是导入导出用到的仓储端口。
type ImportExportRepository interface {
	PersonalInfoRepository
	BorrowRepository
	SupplyExists(ctx context.Context, name, kind, spec, organization string, campus uint8) (bool, error)
	InsertSupply(ctx context.Context, s Supply) error
	// FirstSupplyBy 按名称、种类、规格、组织、校区（非零值）取第一条物资（带软删除条件）。
	FirstSupplyBy(ctx context.Context, name, kind, spec, organization string, campus uint8) (Supply, error)
	LastSupplyID(ctx context.Context, campus uint8, organization, kind, name, spec string) (int, error)
	// LendScoped 执行 stock - n、borrowed + n，带软删除条件（旧版 PassSuppliesRecord）。
	LendScoped(ctx context.Context, supplyID int, n uint) error
	// ExportBorrows 查询校区与组织（非零值）匹配、状态为 3 或 4 的借用记录（不排序，Contact 为密文）。
	ExportBorrows(ctx context.Context, campus uint8, organization string) ([]BorrowRecord, error)
}

// ImportExportService 是管理端导入导出的新应用 API。
type ImportExportService interface {
	Import(ctx context.Context, identity string, cmd ImportCommand) error
	// ExportRows 返回导出数据；身份不是学生事务大厅或管理员时返回 ErrNotSuppliesAdmin。
	ExportRows(ctx context.Context, identity string, campus uint8) ([]ExportRow, error)
}

// importExportService 是导入导出 API 的实现，逐步对应旧版 InsertSuppliesRecord 与 GetExcelData。
type importExportService struct {
	repo ImportExportRepository
	key  KeyProvider
	now  func() time.Time
}

// NewImportExportService 创建导入导出服务。
func NewImportExportService(repo ImportExportRepository, key KeyProvider) ImportExportService {
	return &importExportService{repo: repo, key: key, now: time.Now}
} // 创建导入导出服务

func (s *importExportService) Import(ctx context.Context, identity string, cmd ImportCommand) error {
	info, err := s.repo.FirstPersonalInfo(ctx, cmd.StudentID)
	switch {
	case errors.Is(err, ErrNotFound):
		if err := s.repo.SavePersonalInfo(ctx, PersonalInfo{Name: cmd.Name, Gender: cmd.Gender, StudentID: cmd.StudentID,
			College: cmd.College, Dormitory: cmd.Dormitory, Contact: utils.AesEncrypt(cmd.Contact, s.key())}); err != nil {
			return err
		}
	case err != nil:
		return err
	default:
		_ = utils.AesDecrypt(info.Contact, s.key()) // 旧版查询成功时会解密（空密文 panic）
	}
	if cmd.Kind != suppliesKind {
		exists, err := s.repo.SupplyExists(ctx, cmd.SuppliesName, cmd.Kind, cmd.Spec, identity, cmd.Campus)
		if err != nil {
			return err
		}
		if !exists {
			if err := s.repo.InsertSupply(ctx, Supply{Name: cmd.SuppliesName, Kind: cmd.Kind, Spec: cmd.Spec, Campus: cmd.Campus, Organization: identity}); err != nil {
				return err
			}
		}
	} else {
		exists, err := s.repo.SupplyExists(ctx, cmd.SuppliesName, cmd.Kind, cmd.Spec, identity, cmd.Campus)
		if err != nil {
			return err
		}
		if !exists {
			return ErrFormalSupplyMissing
		}
		supply, err := s.repo.FirstSupplyBy(ctx, cmd.SuppliesName, cmd.Kind, cmd.Spec, identity, cmd.Campus)
		if err != nil {
			return err
		}
		if cmd.Count > supply.Stock {
			return ErrStockNotEnough
		}
		id, err := s.repo.LastSupplyID(ctx, cmd.Campus, identity, cmd.Kind, cmd.SuppliesName, cmd.Spec)
		if err != nil {
			return err
		}
		if err := s.repo.LendScoped(ctx, id, cmd.Count); err != nil {
			return err
		}
	}
	id, err := s.repo.LastSupplyID(ctx, cmd.Campus, identity, cmd.Kind, cmd.SuppliesName, cmd.Spec)
	if err != nil {
		return err
	}
	applyTime := s.now()
	borrowTime := s.now()
	return s.repo.InsertBorrow(ctx, BorrowRecord{Name: cmd.Name, Gender: cmd.Gender, StudentID: cmd.StudentID, College: cmd.College,
		Dormitory: cmd.Dormitory, Contact: utils.AesEncrypt(cmd.Contact, s.key()), Campus: cmd.Campus, SuppliesID: id, Count: cmd.Count,
		Organization: identity, Status: 3, ApplyTime: applyTime, BorrowTime: borrowTime})
} // 导入一条借用中的记录

func (s *importExportService) ExportRows(ctx context.Context, identity string, campus uint8) ([]ExportRow, error) {
	var records []BorrowRecord
	var err error
	switch identity {
	case IdentityStudentAffairs:
		records, err = s.repo.ExportBorrows(ctx, campus, identity)
	case IdentityAdmin:
		records, err = s.repo.ExportBorrows(ctx, campus, "")
	default:
		return nil, ErrNotSuppliesAdmin
	}
	for i := range records {
		records[i].Contact = decryptContact(records[i].Contact, s.key)
	}
	if err != nil {
		return nil, err
	}
	rows := make([]ExportRow, 0, len(records))
	for _, r := range records {
		supply, err := s.repo.FirstSupplyUnscoped(ctx, r.SuppliesID)
		if err != nil {
			return nil, err
		}
		rows = append(rows, ExportRow{Record: r, Supply: supply})
	}
	return rows, nil
} // 导出数据
