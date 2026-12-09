// Package themePreferenceRepository 基于 GORM Gen 实现用户主题偏好仓储，生成模型不出本包。
package themePreferenceRepository

import (
	"context"

	"wejh-go/app/application/themepreference"
	"wejh-go/dao/query"
)

// Repository 是 themepreference.Repository 的 GORM Gen 实现。
type Repository struct {
	q *query.Query
}

// New 用给定的查询入口创建主题偏好仓储。
func New(q *query.Query) *Repository {
	return &Repository{q: q}
} // 创建主题偏好仓储

var _ themepreference.Repository = (*Repository)(nil)

// UpdatePreference 对应 Model(&User{}).Where("id = ?", id).Update("theme_preference", theme)。
func (r *Repository) UpdatePreference(ctx context.Context, userID int64, theme string) error {
	u := r.q.User
	_, err := u.WithContext(ctx).Where(u.ID.Eq(userID)).Update(u.ThemePreference, theme)
	return err
} // 更新用户主题偏好
