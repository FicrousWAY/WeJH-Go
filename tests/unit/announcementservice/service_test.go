package announcementservice

import (
	"context"
	"errors"
	"testing"
	"time"

	"wejh-go/app/application/announcement"
)

// fakeRepo 记录调用并返回预设结果。
type fakeRepo struct {
	rows     []announcement.Record
	err      error
	inserted []announcement.Record
}

func (f *fakeRepo) List(context.Context, int) ([]announcement.Record, error) {
	return f.rows, f.err
} // 返回预设列表

func (f *fakeRepo) Insert(_ context.Context, r announcement.Record) error {
	f.inserted = append(f.inserted, r)
	return f.err
} // 记录插入

func (f *fakeRepo) UpdateNonZero(context.Context, int, string, string) error {
	return f.err
} // 返回预设错误

func (f *fakeRepo) Delete(context.Context, int) error {
	return f.err
} // 返回预设错误

// TestListKeepsNilVersusEmpty 校验空结果为非 nil 空切片、出错时为 nil，与旧版 null/[] 一致。
func TestListKeepsNilVersusEmpty(t *testing.T) {
	got, err := announcement.NewService(&fakeRepo{rows: []announcement.Record{}}).List(context.Background(), 20)
	if err != nil || got == nil || len(got) != 0 {
		t.Fatalf("empty list: got %#v, %v", got, err)
	}
	got, err = announcement.NewService(&fakeRepo{err: errors.New("db")}).List(context.Background(), 20)
	if err == nil || got != nil {
		t.Fatalf("error list: got %#v, %v", got, err)
	}
} // 空列表与错误的返回形态

// TestListNullPublishTimeIsZero 校验 NULL 发布时间映射为零值时间。
func TestListNullPublishTimeIsZero(t *testing.T) {
	ts := time.Date(2024, 2, 29, 12, 34, 56, 0, time.UTC)
	got, err := announcement.NewService(&fakeRepo{rows: []announcement.Record{{ID: 1}, {ID: 2, PublishTime: &ts}}}).List(context.Background(), 20)
	if err != nil || !got[0].PublishTime.IsZero() || !got[1].PublishTime.Equal(ts) {
		t.Fatalf("got %#v, %v", got, err)
	}
} // NULL 发布时间的映射

// TestCreateSetsPublishTime 校验创建时写入当前时间作为发布时间。
func TestCreateSetsPublishTime(t *testing.T) {
	repo := &fakeRepo{}
	before := time.Now()
	if err := announcement.NewService(repo).Create(context.Background(), announcement.CreateCommand{Title: "t"}); err != nil {
		t.Fatal(err)
	}
	if len(repo.inserted) != 1 || repo.inserted[0].PublishTime == nil || repo.inserted[0].PublishTime.Before(before) || repo.inserted[0].ID != 0 {
		t.Fatalf("inserted %#v", repo.inserted)
	}
} // 创建时的发布时间
