package themepreference

import (
	"context"
	"errors"
	"testing"

	"wejh-go/app/application/themepreference"
)

// fakeRepo 记录调用参数并返回预设错误。
type fakeRepo struct {
	id    int64
	theme string
	err   error
}

func (f *fakeRepo) UpdatePreference(_ context.Context, id int64, theme string) error {
	f.id, f.theme = id, theme
	return f.err
} // 记录更新参数

// TestSetPassesValuesAndErrors 校验服务原样传递用户与取值，并返回仓储错误。
func TestSetPassesValuesAndErrors(t *testing.T) {
	repo := &fakeRepo{}
	if err := themepreference.NewService(repo).Set(context.Background(), 7, "dark"); err != nil || repo.id != 7 || repo.theme != "dark" {
		t.Fatalf("got %d %q %v", repo.id, repo.theme, err)
	}
	repo = &fakeRepo{err: errors.New("db")}
	if err := themepreference.NewService(repo).Set(context.Background(), 1, "auto"); err == nil {
		t.Fatal("want error")
	}
} // 服务的参数传递与错误返回
