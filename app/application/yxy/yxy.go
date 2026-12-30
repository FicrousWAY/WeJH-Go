// Package yxy 定义易校园（校车、校园卡、电费、低电量提醒）用例的新应用 API。
// 易校园 HTTP 客户端（含其自带的 Redis 缓存）经 Client 端口注入；旧版 HTTP 协议由 app/compat/legacy 适配。
package yxy

import (
	"context"
	"errors"

	"wejh-go/app/application/user"
)

// ErrNotFound 表示订阅记录不存在。
var ErrNotFound = errors.New("record not found")

// PassThrough 包装需要原样返回给客户端的业务错误（旧版 AbortWithError）；其他错误在旧版中映射为系统异常。
type PassThrough struct{ Err error }

func (e PassThrough) Error() string { return e.Err.Error() } // 返回原始错误信息

func (e PassThrough) Unwrap() error { return e.Err } // 暴露原始错误

// Errors 是易校园相关的业务错误值（旧版 apiException 中的同名错误），由组装处注入。
type Errors struct {
	NotBindYxy, SessionExpired, NotBindCard, CampusMismatch, ParamError error
}

// Client 是易校园服务端口。
type Client interface {
	BusInfo(search string) (interface{}, error)
	BusAnnouncement(page, pageSize int) (interface{}, error)
	CardBalance(deviceID, uid, phoneNum string) (interface{}, error)
	CardRecords(deviceID, uid, phoneNum, queryTime string) (interface{}, error)
	ElecBalance(uid, campus string) (interface{}, error)
	// ElecRoomStrConcat 取房间号（缓存 7 天）。
	ElecRoomStrConcat(ctx context.Context, uid, campus string) (string, error)
	ElecRechargeRecords(uid, campus, page, room string) (interface{}, error)
	// ElecConsumptionRecords 查询用电记录（缓存到当天午夜）。
	ElecConsumptionRecords(ctx context.Context, uid, campus, room string) (interface{}, error)
	// ForgetCardToken 删除校园卡授权令牌缓存，失败时忽略。
	ForgetCardToken(ctx context.Context, uid string)
}

// Subscription 是低电量提醒订阅（JSON 字段名见适配层，旧版 threshold 拼写为 threshhold）。
type Subscription struct {
	ID        int
	UserID    int
	Campus    string
	Threshold int
	Count     int
}

// Repository 是易校园相关的仓储端口。
type Repository interface {
	// FirstSubscriptionExact 对应 Where("user_id = ? AND campus = ?").First；不存在时返回 ErrNotFound。
	FirstSubscriptionExact(ctx context.Context, userID int, campus string) (Subscription, error)
	// FirstSubscription 对应 Where(LowBatteryAlertSubscription{UserID, Campus}).First（零值跳过）；不存在时返回 ErrNotFound。
	FirstSubscription(ctx context.Context, userID int, campus string) (Subscription, error)
	InsertSubscription(ctx context.Context, s *Subscription) error
	// BumpSubscription 对应 Where("user_id = ? AND campus = ?").Updates(map{threshold, count: count + 1})。
	BumpSubscription(ctx context.Context, userID int, campus string, threshold int) error
}

// Accounts 是解除绑定所需的用户模块端口（users 表归用户模块所有）。
type Accounts interface {
	UnbindYxy(ctx context.Context, id int, clearUID bool) error
}

// Service 是易校园的新应用 API。返回的 PassThrough 错误应原样返回，其余为系统异常。
type Service interface {
	BusInfo(search string) (interface{}, error)
	BusAnnouncement(page, pageSize int) (interface{}, error)
	CardBalance(ctx context.Context, u *user.User) (interface{}, error)
	CardRecords(ctx context.Context, u *user.User, queryTime string) (interface{}, error)
	ElecBalance(ctx context.Context, u *user.User, campus string) (interface{}, error)
	ElecRechargeRecords(ctx context.Context, u *user.User, campus, page string) (interface{}, error)
	ElecConsumptionRecords(ctx context.Context, u *user.User, campus string) (interface{}, error)
	Subscribe(ctx context.Context, u *user.User) error
	Subscription(ctx context.Context, u *user.User, campus string) (Subscription, error)
}

// service 是易校园 API 的实现，逐步对应旧版 yxyController 与 yxyServices 中的规则。
type service struct {
	client   Client
	repo     Repository
	accounts Accounts
	errs     Errors
}

// NewService 创建易校园服务。
func NewService(client Client, repo Repository, accounts Accounts, errs Errors) Service {
	return &service{client: client, repo: repo, accounts: accounts, errs: errs}
} // 创建易校园服务

// normalizeCampus 与旧版一致：除 "mgs" 外一律视为 "zhpf"。
func normalizeCampus(campus string) string {
	if campus != "mgs" {
		return "zhpf"
	}
	return campus
} // 归一化校区

// unbind 与旧版 yxyServices.Unbind 一致：清空设备号（clearUID 时也清空易校园 uid），删除令牌缓存；错误被调用方忽略。
func (s *service) unbind(ctx context.Context, u *user.User, clearUID bool) {
	if err := s.accounts.UnbindYxy(ctx, u.ID, clearUID); err != nil {
		return
	}
	s.client.ForgetCardToken(ctx, u.YxyUid)
} // 解绑易校园

func (s *service) BusInfo(search string) (interface{}, error) {
	return s.client.BusInfo(search)
} // 校车信息

func (s *service) BusAnnouncement(page, pageSize int) (interface{}, error) {
	if page < 1 {
		page = 1
	}
	if pageSize > 10 || pageSize < 1 {
		pageSize = 10
	}
	return s.client.BusAnnouncement(page, pageSize)
} // 校车公告（页码与页大小按旧版钳制）

// cardResult 与旧版校园卡接口一致地处理错误：未绑卡解绑并清 uid，会话过期只清设备号，extra 中的错误原样返回。
func (s *service) cardResult(ctx context.Context, u *user.User, result interface{}, err error, extra ...error) (interface{}, error) {
	switch {
	case err == nil:
		return result, nil
	case errors.Is(err, s.errs.NotBindCard):
		s.unbind(ctx, u, true)
		return nil, PassThrough{err}
	case errors.Is(err, s.errs.SessionExpired):
		s.unbind(ctx, u, false)
		return nil, PassThrough{err}
	}
	for _, e := range extra {
		if errors.Is(err, e) {
			return nil, PassThrough{err}
		}
	}
	return nil, err
} // 处理校园卡错误

// cardReady 校验已绑定易校园且设备号存在。
func (s *service) cardReady(u *user.User) error {
	if u.YxyUid == "" {
		return PassThrough{s.errs.NotBindYxy}
	}
	if u.DeviceID == "" {
		return PassThrough{s.errs.SessionExpired}
	}
	return nil
} // 校验校园卡前置条件

func (s *service) CardBalance(ctx context.Context, u *user.User) (interface{}, error) {
	if err := s.cardReady(u); err != nil {
		return nil, err
	}
	balance, err := s.client.CardBalance(u.DeviceID, u.YxyUid, u.PhoneNum)
	return s.cardResult(ctx, u, balance, err)
} // 校园卡余额

func (s *service) CardRecords(ctx context.Context, u *user.User, queryTime string) (interface{}, error) {
	if err := s.cardReady(u); err != nil {
		return nil, err
	}
	records, err := s.client.CardRecords(u.DeviceID, u.YxyUid, u.PhoneNum, queryTime)
	return s.cardResult(ctx, u, records, err, s.errs.ParamError)
} // 校园卡消费记录

// elecError 与旧版电费接口一致：未绑卡解绑并清 uid，校区不符原样返回，其余为系统异常。
func (s *service) elecError(ctx context.Context, u *user.User, err error) error {
	if errors.Is(err, s.errs.NotBindCard) {
		s.unbind(ctx, u, true)
		return PassThrough{err}
	}
	if errors.Is(err, s.errs.CampusMismatch) {
		return PassThrough{err}
	}
	return err
} // 处理电费错误

// mismatchOnly 处理第二次调用的错误：只有校区不符原样返回。
func (s *service) mismatchOnly(err error) error {
	if errors.Is(err, s.errs.CampusMismatch) {
		return PassThrough{err}
	}
	return err
} // 处理记录查询错误

func (s *service) ElecBalance(ctx context.Context, u *user.User, campus string) (interface{}, error) {
	if u.YxyUid == "" {
		return nil, PassThrough{s.errs.NotBindYxy}
	}
	balance, err := s.client.ElecBalance(u.YxyUid, normalizeCampus(campus))
	if err != nil {
		return nil, s.elecError(ctx, u, err)
	}
	return balance, nil
} // 电费余额

// room 取（缓存的）房间号。
func (s *service) room(ctx context.Context, u *user.User, campus string) (string, error) {
	room, err := s.client.ElecRoomStrConcat(ctx, u.YxyUid, campus)
	if err != nil {
		return "", s.elecError(ctx, u, err)
	}
	return room, nil
} // 取房间号

func (s *service) ElecRechargeRecords(ctx context.Context, u *user.User, campus, page string) (interface{}, error) {
	if u.YxyUid == "" {
		return nil, PassThrough{s.errs.NotBindYxy}
	}
	campus = normalizeCampus(campus)
	room, err := s.room(ctx, u, campus)
	if err != nil {
		return nil, err
	}
	records, err := s.client.ElecRechargeRecords(u.YxyUid, campus, page, room)
	if err != nil {
		return nil, s.mismatchOnly(err)
	}
	return records, nil
} // 电费充值记录

func (s *service) ElecConsumptionRecords(ctx context.Context, u *user.User, campus string) (interface{}, error) {
	if u.YxyUid == "" {
		return nil, PassThrough{s.errs.NotBindYxy}
	}
	campus = normalizeCampus(campus)
	room, err := s.room(ctx, u, campus)
	if err != nil {
		return nil, err
	}
	records, err := s.client.ElecConsumptionRecords(ctx, u.YxyUid, campus, room)
	if err != nil {
		return nil, s.mismatchOnly(err)
	}
	return records, nil
} // 电费使用记录

func (s *service) Subscribe(ctx context.Context, u *user.User) error {
	if u.YxyUid == "" {
		return PassThrough{s.errs.NotBindYxy}
	}
	campus, threshold := "zhpf", 20 // 旧版临时兼容：不读请求体，固定为 zhpf 与阈值 20
	_, err := s.repo.FirstSubscriptionExact(ctx, u.ID, campus)
	if errors.Is(err, ErrNotFound) {
		return s.repo.InsertSubscription(ctx, &Subscription{UserID: u.ID, Campus: campus, Threshold: threshold, Count: 1})
	}
	if err != nil {
		return err
	}
	return s.repo.BumpSubscription(ctx, u.ID, campus, threshold)
} // 订阅低电量提醒

func (s *service) Subscription(ctx context.Context, u *user.User, campus string) (Subscription, error) {
	if u.YxyUid == "" {
		return Subscription{}, PassThrough{s.errs.NotBindYxy}
	}
	campus = normalizeCampus(campus)
	sub, err := s.repo.FirstSubscription(ctx, u.ID, campus)
	if !errors.Is(err, ErrNotFound) {
		return sub, err
	}
	sub = Subscription{UserID: u.ID, Campus: campus, Threshold: 20, Count: 0} // 旧版 FirstOrCreate + Attrs
	err = s.repo.InsertSubscription(ctx, &sub)
	return sub, err
} // 查询（不存在则创建）低电量提醒订阅
