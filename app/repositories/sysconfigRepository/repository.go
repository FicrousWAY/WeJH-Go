// Package sysconfigRepository 基于 GORM Gen 实现 configs 表仓储，并提供 Redis 缓存适配。
package sysconfigRepository

import (
	"context"
	"errors"

	"wejh-go/app/application/sysconfig"
	"wejh-go/dao/model"
	"wejh-go/dao/query"

	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

// Repository 是 sysconfig.Repository 的 GORM Gen 实现。
type Repository struct {
	q *query.Query
}

// New 用给定的查询入口创建配置仓储。
func New(q *query.Query) *Repository {
	return &Repository{q: q}
} // 创建配置仓储

var _ sysconfig.Repository = (*Repository)(nil)

// FirstByKey 对应 Where("`key` = ?", key).First（读取时旧版用结构体条件，key 不会为空，结果相同）。
func (r *Repository) FirstByKey(ctx context.Context, key string) (sysconfig.Entry, error) {
	t := r.q.Config
	m, err := t.WithContext(ctx).Where(t.Key.Eq(key)).First()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return sysconfig.Entry{}, sysconfig.ErrNotFound
	}
	if err != nil {
		return sysconfig.Entry{}, err
	}
	e := sysconfig.Entry{ID: int(m.ID), Key: m.Key, Value: m.Value}
	if m.UpdateTime != nil {
		e.UpdateTime = *m.UpdateTime
	}
	return e, nil
} // 按 key 取配置

// Insert 对应 Create(&config)。
func (r *Repository) Insert(ctx context.Context, e sysconfig.Entry) error {
	ut := e.UpdateTime
	return r.q.Config.WithContext(ctx).Create(&model.Config{Key: e.Key, Value: e.Value, UpdateTime: &ut})
} // 插入配置

// UpdateNonZero 对应 DB.Updates(&config)：按主键写入非零值字段。
func (r *Repository) UpdateNonZero(ctx context.Context, e sysconfig.Entry) error {
	t := r.q.Config
	do := t.WithContext(ctx)
	if e.ID != 0 {
		do = do.Where(t.ID.Eq(int64(e.ID)))
	}
	m := model.Config{Key: e.Key, Value: e.Value}
	if !e.UpdateTime.IsZero() {
		ut := e.UpdateTime
		m.UpdateTime = &ut
	}
	_, err := do.Updates(&m)
	return err
} // 写入非零值字段

// DeleteByKey 对应 Where(&Config{Key: key}).Delete(Config{})。
func (r *Repository) DeleteByKey(ctx context.Context, key string) error {
	t := r.q.Config
	do := t.WithContext(ctx)
	if key != "" {
		do = do.Where(t.Key.Eq(key))
	}
	_, err := do.Delete()
	return err
} // 按 key 删除配置

// Cache 是 sysconfig.Cache 的 Redis 实现，使用后台 context（与旧版一致，不受请求取消影响）。
type Cache struct {
	client *redis.Client
}

// NewCache 用给定的 Redis 客户端创建配置缓存。
func NewCache(client *redis.Client) *Cache {
	return &Cache{client: client}
} // 创建配置缓存

var _ sysconfig.Cache = (*Cache)(nil)

// GetMany 用一条 MGET 读取多个 key。
func (c *Cache) GetMany(keys ...string) ([]*string, error) {
	values, err := c.client.MGet(context.Background(), keys...).Result()
	if err != nil {
		return nil, err
	}
	out := make([]*string, len(keys))
	for i, v := range values {
		if text, ok := v.(string); ok {
			out[i] = &text
		}
	}
	return out, nil
} // 批量读取缓存

// Set 无过期写入缓存，忽略错误。
func (c *Cache) Set(key, value string) {
	c.client.Set(context.Background(), key, value, 0)
} // 写入缓存

// Exists 判断缓存中是否存在该 key（出错视为不存在）。
func (c *Cache) Exists(key string) bool {
	return c.client.Exists(context.Background(), key).Val() == 1
} // 检查缓存

// Del 删除缓存，忽略错误。
func (c *Cache) Del(key string) {
	c.client.Del(context.Background(), key)
} // 删除缓存
