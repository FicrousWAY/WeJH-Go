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

// fakeRepo 返回预设用户并记录写入；没有列出的仓储方法会因嵌入的 nil 接口而 panic。
type fakeRepo struct {
	user.Repository
	u     user.User
	saved []user.User
	theme string
	err   error
}

func (f *fakeRepo) FirstByID(context.Context, int) (user.User, error) {
	return f.u, nil
} // 返回预设用户

func (f *fakeRepo) FirstByUsername(context.Context, string) (user.User, error) {
	return f.u, nil
} // 返回预设用户

func (f *fakeRepo) FirstByWechatOpenID(context.Context, string) (user.User, error) {
	return user.User{}, user.ErrNotFound
} // 总是找不到

func (f *fakeRepo) SaveAllColumns(_ context.Context, u user.User) error {
	f.saved = append(f.saved, u)
	return f.err
} // 记录整行写回

func (f *fakeRepo) UpdateThemePreference(_ context.Context, _ int, theme string) error {
	f.theme = theme
	return f.err
} // 记录主题偏好

// TestGetByIDDecryptsWithSalt 校验敏感字段解密并去掉以 JHPassword 为盐的后缀，且密钥总被读取。
func TestGetByIDDecryptsWithSalt(t *testing.T) {
	const key = "0123456789abcdef"
	salt := "hash"
	calls := 0
	keyFn := func(context.Context) string { calls++; return key } // 计数并返回测试密钥
	repo := &fakeRepo{u: user.User{JHPassword: salt, ZFPassword: utils.AesEncrypt("zf"+salt, key), PhoneNum: utils.AesEncrypt("138"+salt, key)}}
	u, err := user.NewService(repo, keyFn, user.Ports{}).GetByID(context.Background(), 1)
	if err != nil || u.ZFPassword != "zf" || u.PhoneNum != "138" || u.LibPassword != "" {
		t.Fatalf("got %#v %v", u, err)
	}
	if _, err := user.NewService(&fakeRepo{}, keyFn, user.Ports{}).GetByID(context.Background(), 1); err != nil || calls != 2 {
		t.Fatalf("key read %d times, err %v", calls, err)
	}
} // 敏感字段解密

// TestAuthenticateBranches 校验管理员等类型比较本地哈希，本科生与研究生交给统一用户中心，且错误原样返回。
func TestAuthenticateBranches(t *testing.T) {
	sum := sha256.Sum256([]byte("pw"))
	centerErr := errors.New("center")
	var centerCalls []string
	center := func(sid, pw string) error { centerCalls = append(centerCalls, sid+":"+pw); return centerErr }   // 记录调用并返回预设错误
	svc := user.NewService(&fakeRepo{}, func(context.Context) string { return "" }, user.Ports{Login: center}) // 空密钥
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

// TestLoginYxySavesOnce 校验易校园登录成功后只整行写回一次，且三个字段与加密结果都正确；登录失败时不写入。
func TestLoginYxySavesOnce(t *testing.T) {
	const key = "0123456789abcdef"
	repo := &fakeRepo{err: errors.New("db")} // 写回错误被忽略
	var loginErr error
	ports := user.Ports{
		NewDeviceID:    func() string { return "device" },                               // 固定设备号
		YxyLoginByCode: func(_, _, _ string) (string, error) { return "uid", loginErr }, // 返回预设结果
	}
	svc := user.NewService(repo, func(context.Context) string { return key }, ports) // 固定密钥
	if err := svc.LoginYxy(context.Background(), &user.User{ID: 3, JHPassword: "salt", ZFPassword: "zf"}, "code", "138"); err != nil {
		t.Fatal(err)
	}
	want := user.User{ID: 3, JHPassword: "salt", ZFPassword: utils.AesEncrypt("zfsalt", key), DeviceID: "device", YxyUid: "uid", PhoneNum: utils.AesEncrypt("138salt", key)}
	if len(repo.saved) != 1 || repo.saved[0] != want {
		t.Fatalf("saved %+v", repo.saved)
	}
	loginErr = errors.New("wrong code")
	if err := svc.LoginYxy(context.Background(), &user.User{}, "code", "138"); !errors.Is(err, loginErr) || len(repo.saved) != 1 {
		t.Fatalf("err %v, saves %d", err, len(repo.saved))
	}
} // 易校园登录只写回一次

// TestSetThemePreference 校验取值原样写入，仓储错误原样返回。
func TestSetThemePreference(t *testing.T) {
	repo := &fakeRepo{}
	svc := user.NewService(repo, nil, user.Ports{})
	if err := svc.SetThemePreference(context.Background(), 7, "dark"); err != nil || repo.theme != "dark" {
		t.Fatalf("theme %q err %v", repo.theme, err)
	}
	repo.err = errors.New("db")
	if err := svc.SetThemePreference(context.Background(), 7, "auto"); !errors.Is(err, repo.err) {
		t.Fatalf("err %v", err)
	}
} // 保存主题偏好
