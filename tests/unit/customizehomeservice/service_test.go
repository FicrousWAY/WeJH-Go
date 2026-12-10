package customizehomeservice

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"wejh-go/app/application/customizehome"
	"wejh-go/app/application/lesson"
)

// fakeHomeRepo 用内存记录模拟首页仓储。
type fakeHomeRepo struct {
	rec      *customizehome.Record
	inserted []customizehome.Record
	updated  []customizehome.Record
}

func (f *fakeHomeRepo) FirstByUsername(context.Context, string) (customizehome.Record, error) {
	if f.rec == nil {
		return customizehome.Record{}, customizehome.ErrNotFound
	}
	return *f.rec, nil
} // 返回预设记录或未找到

func (f *fakeHomeRepo) Insert(_ context.Context, r customizehome.Record) error {
	f.inserted = append(f.inserted, r)
	return nil
} // 记录插入

func (f *fakeHomeRepo) UpdateNonZero(_ context.Context, r customizehome.Record) error {
	f.updated = append(f.updated, r)
	return nil
} // 记录更新

// TestGetSplitsAndKeepsEmptyItem 校验按 ";" 拆分，空内容得到 [""]，未找到时返回 ErrNotFound。
func TestGetSplitsAndKeepsEmptyItem(t *testing.T) {
	ctx := context.Background()
	got, err := customizehome.NewService(&fakeHomeRepo{rec: &customizehome.Record{Content: "a;b"}}).Get(ctx, "u")
	if err != nil || !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatalf("got %#v %v", got, err)
	}
	got, _ = customizehome.NewService(&fakeHomeRepo{rec: &customizehome.Record{}}).Get(ctx, "u")
	if !reflect.DeepEqual(got, []string{""}) {
		t.Fatalf("empty: %#v", got)
	}
	if _, err := customizehome.NewService(&fakeHomeRepo{}).Get(ctx, "u"); !errors.Is(err, customizehome.ErrNotFound) {
		t.Fatalf("not found: %v", err)
	}
} // 查询首页的拆分与未找到

// TestSaveCreatesOrUpdates 校验没有记录时创建、有记录时按原主键更新，内容用 ";" 连接。
func TestSaveCreatesOrUpdates(t *testing.T) {
	ctx := context.Background()
	repo := &fakeHomeRepo{}
	_ = customizehome.NewService(repo).Save(ctx, "u", nil)
	if len(repo.inserted) != 1 || repo.inserted[0] != (customizehome.Record{Username: "u"}) {
		t.Fatalf("inserted %#v", repo.inserted)
	}
	repo = &fakeHomeRepo{rec: &customizehome.Record{ID: 7, Username: "u", Content: "old"}}
	_ = customizehome.NewService(repo).Save(ctx, "u", []string{"x", "y"})
	if len(repo.updated) != 1 || repo.updated[0] != (customizehome.Record{ID: 7, Username: "u", Content: "x;y"}) || len(repo.inserted) != 0 {
		t.Fatalf("updated %#v inserted %#v", repo.updated, repo.inserted)
	}
} // 保存首页的创建与更新分支

// fakeLessonRepo 记录插入的课程。
type fakeLessonRepo struct{ inserted []lesson.Lesson }

func (f *fakeLessonRepo) Insert(_ context.Context, l lesson.Lesson) error {
	f.inserted = append(f.inserted, l)
	return nil
} // 记录插入

func (f *fakeLessonRepo) Find(context.Context, string, string, string) ([]lesson.Lesson, error) {
	return []lesson.Lesson{}, nil
} // 返回空列表

func (f *fakeLessonRepo) UpdateNonZero(context.Context, lesson.Lesson) error {
	return nil
} // 不做任何事

func (f *fakeLessonRepo) Delete(context.Context, int64, string) error {
	return nil
} // 不做任何事

// TestLessonCreateIgnoresID 校验创建课程时主键交给数据库生成。
func TestLessonCreateIgnoresID(t *testing.T) {
	repo := &fakeLessonRepo{}
	_ = lesson.NewService(repo).Create(context.Background(), lesson.Lesson{ID: 5, Username: "u", Term: "上"})
	if len(repo.inserted) != 1 || repo.inserted[0].ID != 0 || repo.inserted[0].Username != "u" {
		t.Fatalf("inserted %#v", repo.inserted)
	}
} // 创建课程不带主键
