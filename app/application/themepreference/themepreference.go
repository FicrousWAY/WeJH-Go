// Package themepreference 定义用户深色/浅色/自动主题偏好用例的新应用 API 与仓储端口。
// 旧版 HTTP 协议由 app/compat/legacy 适配；取值校验（light/dark/auto）属于旧版请求绑定规则，由适配层完成。
package themepreference

import (
	"context"

	"go.uber.org/zap"
)

// Repository 是主题偏好服务依赖的仓储端口。
//
// UpdatePreference 与旧版一致：按用户主键更新 users.theme_preference 一列，不存在的用户不报错。
type Repository interface {
	UpdatePreference(ctx context.Context, userID int64, theme string) error
}

// Service 是主题偏好的新应用 API。
type Service interface {
	Set(ctx context.Context, userID int64, theme string) error
}

// service 是主题偏好 API 的实现；日志内容与旧版 userServices.UpdateUserThemePreference 相同。
type service struct {
	repo Repository
}

// NewService 创建主题偏好服务。
func NewService(repo Repository) Service {
	return &service{repo: repo}
} // 创建主题偏好服务

func (s *service) Set(ctx context.Context, userID int64, theme string) error {
	if err := s.repo.UpdatePreference(ctx, userID, theme); err != nil {
		zap.L().Error("更新用户主题偏好数据库失败", zap.Uint("userID", uint(userID)), zap.Error(err))
		return err
	}
	zap.L().Info("更新用户主题偏好成功", zap.Uint("userID", uint(userID)), zap.String("theme", theme))
	return nil
} // 保存用户主题偏好
