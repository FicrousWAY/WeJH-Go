package userservice

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"

	"wejh-go/app/application/user"
	"wejh-go/app/utils"
)

// fakeRepo 返回预设用户。
type fakeRepo struct{ u user.User }

func (f fakeRepo) FirstByID(context.Context, int) (user.User, error) {
	return f.u, nil
} // 返回预设用户

func (f fakeRepo) FirstByUsername(context.Context, string) (user.User, error) {
	return f.u, nil
} // 返回预设用户

func (f fakeRepo) FirstByWechatOpenID(context.Context, string) (user.User, error) {
	return user.User{}, user.ErrNotFound
} // 总是找不到

func (f fakeRepo) FirstByStudentIDExact(context.Context, string) (user.User, error) {
	return f.u, nil
} // 返回预设用户

func (f fakeRepo) Insert(context.Context, *user.User) error {
	return nil
} // 不做任何事

func (f fakeRepo) SaveAllColumns(context.Context, user.User) error {
	return nil
} // 不做任何事

func (f fakeRepo) UpdateNonZero(context.Context, user.User) error {
	return nil
} // 不做任何事

func (f fakeRepo) DeleteByID(context.Context, int) error {
	return nil
} // 不做任何事

// TestGetByIDDecryptsWithSalt 校验敏感字段解密并去掉以 JHPassword 为盐的后缀，且密钥总被读取。
func TestGetByIDDecryptsWithSalt(t *testing.T) {
	const key = "0123456789abcdef"
	salt := "hash"
	calls := 0
	keyFn := func() string { calls++; return key } // 计数并返回测试密钥
	repo := fakeRepo{u: user.User{JHPassword: salt, ZFPassword: utils.AesEncrypt("zf"+salt, key), PhoneNum: utils.AesEncrypt("138"+salt, key)}}
	u, err := user.NewService(repo, keyFn, user.Ports{}).GetByID(context.Background(), 1)
	if err != nil || u.ZFPassword != "zf" || u.PhoneNum != "138" || u.LibPassword != "" {
		t.Fatalf("got %#v %v", u, err)
	}
	if _, err := user.NewService(fakeRepo{}, keyFn, user.Ports{}).GetByID(context.Background(), 1); err != nil || calls != 2 {
		t.Fatalf("key read %d times, err %v", calls, err)
	}
} // 敏感字段解密

// TestAuthenticateBranches 校验管理员等类型比较本地哈希，本科生与研究生交给统一用户中心，且错误原样返回。
func TestAuthenticateBranches(t *testing.T) {
	sum := sha256.Sum256([]byte("pw"))
	centerErr := errors.New("center")
	var centerCalls []string
	center := func(sid, pw string) error { centerCalls = append(centerCalls, sid+":"+pw); return centerErr } // 记录调用并返回预设错误
	svc := user.NewService(fakeRepo{}, func() string { return "" }, user.Ports{Login: center})               // 空密钥
	ctx := context.Background()
	admin := &user.User{Type: user.Admin, Username: "a", JHPassword: hex.EncodeToString(sum[:])}
	if err := svc.Authenticate(ctx, admin, "pw"); err != nil {
		t.Fatalf("admin ok: %v", err)
	}
	if err := svc.Authenticate(ctx, admin, "bad"); !errors.Is(err, user.ErrWrongPassword) {
		t.Fatalf("admin bad: %v", err)
	}
	for _, typ := range []int{user.Undergraduate, user.Postgraduate} {
		if err := svc.Authenticate(ctx, &user.User{Type: typ, Username: "s"}, "x"); !errors.Is(err, centerErr) {
			t.Fatalf("type %d: %v", typ, err)
		}
	}
	if len(centerCalls) != 2 || centerCalls[0] != "s:x" {
		t.Fatalf("center calls %v", centerCalls)
	}
	if u := svc.FindByWechatOpenID(ctx, "o"); u != nil {
		t.Fatalf("want nil, got %#v", u)
	}
} // 登录校验分支
