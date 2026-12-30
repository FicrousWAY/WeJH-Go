package supplies

import (
	"context"
	"errors"

	"wejh-go/app/utils"
)

// ErrNotFound 表示记录不存在（对应 GORM 的 ErrRecordNotFound）。
var ErrNotFound = errors.New("record not found")

// PersonalInfo 是借用人的个人信息；Contact 在库中以 AES 加密存储。
type PersonalInfo struct {
	Name      string
	Gender    string
	StudentID string
	College   string
	Dormitory string
	Contact   string
}

// PersonalInfoRepository 是个人信息的仓储端口。
type PersonalInfoRepository interface {
	// FirstPersonalInfo 对应 Where(&PersonalInfo{StudentID: sid}).First：学号为空时不加条件；不存在时返回 ErrNotFound。
	FirstPersonalInfo(ctx context.Context, studentID string) (PersonalInfo, error)
	// SavePersonalInfo 对应 Omit("id").Save(&info)：学号为空时直接插入；否则按学号 UPDATE 全部列，没有行被修改时改为 upsert。
	SavePersonalInfo(ctx context.Context, info PersonalInfo) error
}

// KeyProvider 返回加密密钥；同一请求内由入口预取，逐条解密时不会重复访问 Redis。
type KeyProvider func(ctx context.Context) string

// PersonalInfoService 是个人信息的新应用 API。
type PersonalInfoService interface {
	// Get 与旧版 GetPersonalInfoByStudentID 一致：找不到时返回只含学号的记录且不报错；
	// 找到时解密联系方式（空密文会与旧版一样 panic）。
	Get(ctx context.Context, studentID string) (*PersonalInfo, error)
	// Save 加密联系方式后创建或覆盖个人信息。
	Save(ctx context.Context, info PersonalInfo) error
}

// personalInfoService 是个人信息 API 的实现。
type personalInfoService struct {
	repo PersonalInfoRepository
	key  KeyProvider
}

// NewPersonalInfoService 创建个人信息服务。
func NewPersonalInfoService(repo PersonalInfoRepository, key KeyProvider) PersonalInfoService {
	return &personalInfoService{repo: repo, key: key}
} // 创建个人信息服务

func (s *personalInfoService) Get(ctx context.Context, studentID string) (*PersonalInfo, error) {
	info, err := s.repo.FirstPersonalInfo(ctx, studentID)
	if errors.Is(err, ErrNotFound) {
		return &PersonalInfo{StudentID: studentID}, nil
	}
	if err != nil {
		return nil, err
	}
	info.Contact = utils.AesDecrypt(info.Contact, s.key(ctx))
	return &info, nil
} // 查询个人信息

func (s *personalInfoService) Save(ctx context.Context, info PersonalInfo) error {
	info.Contact = utils.AesEncrypt(info.Contact, s.key(ctx))
	return s.repo.SavePersonalInfo(ctx, info)
} // 保存个人信息
