// Package sysconfig 实现系统配置（configs 表 + Redis 缓存）的新应用 API，语义与旧版 app/config 逐一对应：
// 读取先查 Redis，未命中时读数据库并把结果（找不到时为空字符串）无过期写回 Redis；
// 写入先写 Redis，再按 key 新建或更新记录；检查只看 Redis 中是否存在；删除同时删 Redis 与数据库。
package sysconfig

import (
	"context"
	"errors"
	"time"

	"go.uber.org/zap"
)

// ErrNotFound 表示 configs 表中没有该 key。
var ErrNotFound = errors.New("record not found")

// 配置项的 key，取值与旧版 app/config 相同（webp 前缀历史上存放在 jpgUrlKey 中）。
const (
	keyInit          = "initKey"
	keyEncrypt       = "encryptKey"
	keySchoolBusURL  = "schoolBusUrlKey"
	keyWebpURL       = "jpgUrlKey"
	keyFileURL       = "fileUrlKey"
	keyRegisterTips  = "registerTipsKey"
	keyBusConfigURL  = "busConfigUrlKey"
	keyTermYear      = "termYearKey"
	keyTerm          = "termKey"
	keyTermStartDate = "termStartDate"
	keyScoreTermYear = "scoreTermYearKey"
	keyScoreTerm     = "scoreTermKey"
)

// Entry 是 configs 表中的一条记录。
type Entry struct {
	ID         int
	Key        string
	Value      string
	UpdateTime time.Time
}

// Repository 是 configs 表的仓储端口。
type Repository interface {
	// FirstByKey 取该 key 主键最小的记录；不存在时返回 ErrNotFound。
	FirstByKey(ctx context.Context, key string) (Entry, error)
	Insert(ctx context.Context, e Entry) error
	// UpdateNonZero 按主键写入非零值字段（旧版 DB.Updates(&config)：空 value 不会写入）。
	UpdateNonZero(ctx context.Context, e Entry) error
	DeleteByKey(ctx context.Context, key string) error
}

// Cache 是 Redis 缓存端口；与旧版一致，写入与删除的错误被忽略，Exists 出错视为不存在。
type Cache interface {
	// GetMany 一次往返读取多个 key；结果与 keys 一一对应，未命中的为 nil。
	GetMany(keys ...string) ([]*string, error)
	Set(key, value string)
	Exists(key string) bool
	Del(key string)
}

// SystemInfo 是 /systeminfo 设置、/info 读取的九项配置。
type SystemInfo struct {
	Year, Term, TermStartDate, ScoreYear, ScoreTerm string
	JpgURL, FileURL, RegisterTips, SchoolBusURL     string
}

// Store 是系统配置的新应用 API。
type Store struct {
	repo  Repository
	cache Cache
	now   func() time.Time
}

// NewStore 创建系统配置。
func NewStore(repo Repository, cache Cache) *Store {
	return &Store{repo: repo, cache: cache, now: time.Now}
} // 创建系统配置

// getMany 一次往返读取多项配置；未命中的逐项读数据库，并把结果（找不到时为空字符串）写回缓存，与旧版 getConfig 一致。
func (s *Store) getMany(keys ...string) []string {
	cached, err := s.cache.GetMany(keys...)
	if err != nil {
		zap.L().Warn("读取配置缓存失败", zap.Error(err))
		cached = make([]*string, len(keys))
	}
	out := make([]string, len(keys))
	for i, key := range keys {
		if cached[i] != nil {
			out[i] = *cached[i]
		} else {
			out[i] = s.load(key)
		}
	}
	return out
} // 批量读取配置

// load 从数据库读取一项配置并写回缓存。
func (s *Store) load(key string) string {
	e, _ := s.repo.FirstByKey(context.Background(), key)
	s.cache.Set(key, e.Value)
	return e.Value
} // 回源读取配置

func (s *Store) get(key string) string {
	return s.getMany(key)[0]
} // 读取一项配置

// set 与旧版 setConfig 一致。
func (s *Store) set(key, value string) error {
	ctx := context.Background()
	s.cache.Set(key, value)
	e, err := s.repo.FirstByKey(ctx, key)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return err
	}
	if errors.Is(err, ErrNotFound) {
		return s.repo.Insert(ctx, Entry{Key: key, Value: value, UpdateTime: s.now()})
	}
	e.Value = value
	e.UpdateTime = s.now()
	return s.repo.UpdateNonZero(ctx, e)
} // 写入配置

// del 与旧版 delConfig 一致。
func (s *Store) del(key string) error {
	s.cache.Del(key)
	return s.repo.DeleteByKey(context.Background(), key)
} // 删除配置

// encryptKeyContextKey 是预取的加密密钥在请求 context 中的键。
type encryptKeyContextKey struct{}

// WithEncryptKey 把 Gate 预取的加密密钥放入请求 context，供 EncryptKey 使用。
func WithEncryptKey(ctx context.Context, key string) context.Context {
	return context.WithValue(ctx, encryptKeyContextKey{}, key)
} // 保存预取的密钥

// Gate 供每个请求入口的初始化守卫使用：一次往返同时读取初始化标记（值为 "True" 才算已初始化）与加密密钥。
// 密钥只有命中缓存时才返回（ok 为 true）；未命中时留给真正需要密钥的步骤回源，与旧版写回缓存的时机一致。
func (s *Store) Gate() (initialized bool, encryptKey string, ok bool) {
	cached, err := s.cache.GetMany(keyInit, keyEncrypt)
	if err != nil {
		zap.L().Warn("读取配置缓存失败", zap.Error(err))
		cached = make([]*string, 2)
	}
	if cached[0] != nil {
		initialized = *cached[0] == "True"
	} else {
		initialized = s.load(keyInit) == "True"
	}
	if cached[1] == nil {
		return initialized, "", false
	}
	return initialized, *cached[1], true
} // 读取初始化标记并预取加密密钥

// EncryptKey 返回敏感字段加密密钥：优先使用本次请求入口已预取的值，因此一个请求内无论解密多少条记录都不再访问 Redis。
func (s *Store) EncryptKey(ctx context.Context) string {
	if key, ok := ctx.Value(encryptKeyContextKey{}).(string); ok {
		return key
	}
	return s.get(keyEncrypt)
} // 读取加密密钥

// SetEncryptKey 设置加密密钥。
func (s *Store) SetEncryptKey(v string) error { return s.set(keyEncrypt, v) } // 设置加密密钥

// WebpURL 返回图片 URL 前缀。
func (s *Store) WebpURL() string { return s.get(keyWebpURL) } // 读取图片 URL 前缀

// FileURL 返回导出文件 URL 前缀。
func (s *Store) FileURL() string { return s.get(keyFileURL) } // 读取文件 URL 前缀

// BusConfigURL 返回校车配置跳转地址。
func (s *Store) BusConfigURL() string { return s.get(keyBusConfigURL) } // 读取校车配置地址

// SetBusConfigURL 对应 upstream main 的 config.SetBusConfigUrl（PR #119，D-055）。
func (s *Store) SetBusConfigURL(v string) error { return s.set(keyBusConfigURL, v) } // 设置校车配置地址

// SetInit 标记系统已初始化。
func (s *Store) SetInit() error { return s.set(keyInit, "True") } // 标记已初始化

// ResetInit 与旧版 ResetInit 接口一致：已设置时删除加密密钥与学期信息（删除全部三项后才检查错误），最后标记未初始化。
func (s *Store) ResetInit() error {
	if s.cache.Exists(keyEncrypt) {
		if err := s.del(keyEncrypt); err != nil {
			return err
		}
	}
	if s.cache.Exists(keyTermYear) && s.cache.Exists(keyTerm) && s.cache.Exists(keyTermStartDate) {
		errs := []error{s.del(keyTermYear), s.del(keyTerm), s.del(keyTermStartDate)}
		for _, err := range errs {
			if err != nil {
				return err
			}
		}
	}
	return s.set(keyInit, "False")
} // 重置初始化状态

// SetSystemInfo 与旧版一致地依次写入九项配置，遇错即停。
func (s *Store) SetSystemInfo(info SystemInfo) error {
	for _, kv := range [][2]string{
		{keyTermYear, info.Year}, {keyTerm, info.Term}, {keyTermStartDate, info.TermStartDate},
		{keyScoreTermYear, info.ScoreYear}, {keyScoreTerm, info.ScoreTerm}, {keySchoolBusURL, info.SchoolBusURL},
		{keyWebpURL, info.JpgURL}, {keyFileURL, info.FileURL}, {keyRegisterTips, info.RegisterTips},
	} {
		if err := s.set(kv[0], kv[1]); err != nil {
			return err
		}
	}
	return nil
} // 设置系统信息

// Info 一次往返读取 /info 所需的九项配置（旧版逐项读取，共九次）。
func (s *Store) Info() SystemInfo {
	v := s.getMany(keyTermYear, keyTerm, keyTermStartDate, keyScoreTermYear, keyScoreTerm, keySchoolBusURL, keyWebpURL, keyFileURL, keyRegisterTips)
	return SystemInfo{Year: v[0], Term: v[1], TermStartDate: v[2], ScoreYear: v[3], ScoreTerm: v[4],
		SchoolBusURL: v[5], JpgURL: v[6], FileURL: v[7], RegisterTips: v[8]}
} // 读取 /info 所需配置
