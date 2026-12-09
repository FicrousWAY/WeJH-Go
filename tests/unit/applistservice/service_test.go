package applistservice

import (
	"context"
	"testing"

	"wejh-go/app/application/applist"
)

// fakeRepo 记录服务传给仓储的参数。
type fakeRepo struct {
	inserted, updated []applist.AppList
	deleted           []int64
}

func (f *fakeRepo) List(context.Context, int) ([]applist.AppList, error) {
	return []applist.AppList{}, nil
} // 返回空列表

func (f *fakeRepo) Insert(_ context.Context, a applist.AppList) error {
	f.inserted = append(f.inserted, a)
	return nil
} // 记录插入

func (f *fakeRepo) UpdateNonZero(_ context.Context, a applist.AppList) error {
	f.updated = append(f.updated, a)
	return nil
} // 记录更新

func (f *fakeRepo) Delete(_ context.Context, id int64) error {
	f.deleted = append(f.deleted, id)
	return nil
} // 记录删除

// TestServicePassesFieldsUnchanged 校验服务原样传递字段、创建时不带 ID、空列表非 nil。
func TestServicePassesFieldsUnchanged(t *testing.T) {
	repo := &fakeRepo{}
	svc := applist.NewService(repo)
	ctx := context.Background()
	if got, err := svc.List(ctx, 10); err != nil || got == nil {
		t.Fatalf("list: %#v %v", got, err)
	}
	_ = svc.Create(ctx, applist.CreateCommand{Title: "a", Route: "/r", BackgroundColor: "#f", Icon: "i", Require: "zf"})
	_ = svc.Update(ctx, applist.UpdateCommand{ID: 3, Icon: "x"})
	_ = svc.Delete(ctx, 4)
	want := applist.AppList{Title: "a", Route: "/r", BackgroundColor: "#f", Icon: "i", Require: "zf"}
	if len(repo.inserted) != 1 || repo.inserted[0] != want {
		t.Fatalf("inserted %#v", repo.inserted)
	}
	if len(repo.updated) != 1 || repo.updated[0] != (applist.AppList{ID: 3, Icon: "x"}) {
		t.Fatalf("updated %#v", repo.updated)
	}
	if len(repo.deleted) != 1 || repo.deleted[0] != 4 {
		t.Fatalf("deleted %#v", repo.deleted)
	}
} // 服务对仓储的调用参数
