// Package yxyRepository 基于 GORM Gen 实现易校园相关仓储（解绑、低电量提醒订阅），生成模型不出本包。
package yxyRepository

import (
	"context"
	"errors"

	"wejh-go/app/application/yxy"
	"wejh-go/dao/model"
	"wejh-go/dao/query"

	"gorm.io/gorm"
)

// Repository 是 yxy.Repository 的 GORM Gen 实现。
type Repository struct {
	q *query.Query
}

// New 用给定的查询入口创建易校园仓储。
func New(q *query.Query) *Repository {
	return &Repository{q: q}
} // 创建易校园仓储

var _ yxy.Repository = (*Repository)(nil)

// Unbind 对应 Model(&User{}).Where("id = ?", id).Updates(map{"device_id": "", ["yxy_uid": ""]})。
func (r *Repository) Unbind(ctx context.Context, userID int, clearUID bool) error {
	u := r.q.User
	updates := map[string]interface{}{"device_id": ""}
	if clearUID {
		updates["yxy_uid"] = ""
	}
	_, err := u.WithContext(ctx).Where(u.ID.Eq(int64(userID))).Updates(updates)
	return err
} // 解绑易校园

func subFromModel(m *model.LowBatteryAlertSubscription) yxy.Subscription {
	return yxy.Subscription{ID: int(m.ID), UserID: int(m.UserID), Campus: m.Campus, Threshold: int(m.Threshold), Count: int(m.Count)}
} // 生成模型映射为订阅

// firstSub 把 First 的结果映射为订阅与 ErrNotFound。
func firstSub(m *model.LowBatteryAlertSubscription, err error) (yxy.Subscription, error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return yxy.Subscription{}, yxy.ErrNotFound
	}
	if err != nil {
		return yxy.Subscription{}, err
	}
	return subFromModel(m), nil
} // 映射单条订阅

// FirstSubscriptionExact 对应 Where("user_id = ? AND campus = ?", id, campus).First。
func (r *Repository) FirstSubscriptionExact(ctx context.Context, userID int, campus string) (yxy.Subscription, error) {
	t := r.q.LowBatteryAlertSubscription
	return firstSub(t.WithContext(ctx).Where(t.UserID.Eq(int64(userID)), t.Campus.Eq(campus)).First())
} // 按用户与校区精确查询订阅

// FirstSubscription 对应 FirstOrCreate 中的 Where(LowBatteryAlertSubscription{UserID, Campus}).First（零值跳过）。
func (r *Repository) FirstSubscription(ctx context.Context, userID int, campus string) (yxy.Subscription, error) {
	t := r.q.LowBatteryAlertSubscription
	do := t.WithContext(ctx)
	if userID != 0 {
		do = do.Where(t.UserID.Eq(int64(userID)))
	}
	if campus != "" {
		do = do.Where(t.Campus.Eq(campus))
	}
	return firstSub(do.First())
} // 按非零条件查询订阅

// InsertSubscription 对应 Create(&subscription)，回填主键。
func (r *Repository) InsertSubscription(ctx context.Context, s *yxy.Subscription) error {
	m := &model.LowBatteryAlertSubscription{UserID: int64(s.UserID), Campus: s.Campus, Threshold: int64(s.Threshold), Count: int64(s.Count)}
	err := r.q.LowBatteryAlertSubscription.WithContext(ctx).Create(m)
	s.ID = int(m.ID)
	return err
} // 插入订阅

// BumpSubscription 对应 Where("user_id = ? AND campus = ?").Updates(map{"threshold": t, "count": Expr("count + 1")})。
func (r *Repository) BumpSubscription(ctx context.Context, userID int, campus string, threshold int) error {
	t := r.q.LowBatteryAlertSubscription
	_, err := t.WithContext(ctx).Where(t.UserID.Eq(int64(userID)), t.Campus.Eq(campus)).
		UpdateSimple(t.Threshold.Value(int64(threshold)), t.Count.Add(1))
	return err
} // 更新阈值并累加订阅次数
