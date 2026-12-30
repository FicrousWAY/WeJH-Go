package compatlegacy_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"wejh-go/app/application/theme"
	"wejh-go/app/application/user"
	"wejh-go/app/compat/legacy"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

// G-1：微信 code 换取 openID 无法离线成功，差分门禁只能观察失败分支。以下用注入的端口驱动两个成功分支，
// 并与冻结旧版（5e35679 userController/auth.go、reg.go）的输出逐字节比较。

// fakeUsers 只实现微信流程用到的方法，其余方法调用会因嵌入的 nil 接口而 panic。
type fakeUsers struct {
	user.Service
	openID   string
	found    *user.User
	register user.RegisterCommand
}

func (f *fakeUsers) WechatOpenID(code string) (string, error) {
	return f.openID, nil
} // 返回预设 openID

func (f *fakeUsers) FindByWechatOpenID(_ context.Context, openID string) *user.User {
	if openID != f.openID {
		return nil
	}
	return f.found
} // 按 openID 返回预设用户

func (f *fakeUsers) RegisterStudent(_ context.Context, cmd user.RegisterCommand) (*user.User, error) {
	f.register = cmd
	return &user.User{ID: 7, Username: cmd.Username, StudentID: cmd.StudentID}, nil
} // 记录注册命令

// fakeThemes 只实现注册用到的 EnsureDefault。
type fakeThemes struct {
	theme.Service
	ensured []string
}

func (f *fakeThemes) EnsureDefault(_ context.Context, studentID string) error {
	f.ensured = append(f.ensured, studentID)
	return nil
} // 记录默认主题权限

// serveWithSession 以旧版错误中间件与 Cookie 会话执行单个处理器。
func serveWithSession(h gin.HandlerFunc, body string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(legacy.ErrHandler(), sessions.Sessions("wejh-session", cookie.NewStore([]byte("test-secret"))))
	r.POST("/x", h)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	return w
} // 执行带会话的处理器

// legacyBody 用冻结旧版的写法（gin.H 信封）生成期望的响应正文。
func legacyBody(data interface{}) string {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"data": data, "code": 1, "msg": "OK"}) }) // 旧版 utils.JsonSuccessResponse 的写法
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	return w.Body.String()
} // 生成旧版成功响应正文

// checkSessionCookie 确认写入了与旧版相同属性的会话 Cookie（Path=/api，7 天）。
func checkSessionCookie(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	sc := w.Header().Get("Set-Cookie")
	if !strings.Contains(sc, "wejh-session=") || !strings.Contains(sc, "Path=/api") || !strings.Contains(sc, "Max-Age=604800") {
		t.Fatalf("session cookie = %q", sc)
	}
} // 校验会话 Cookie

// TestWeChatLoginSuccessMatchesLegacy 覆盖 POST /api/user/login/wechat 的成功分支。
func TestWeChatLoginSuccessMatchesLegacy(t *testing.T) {
	created := time.Date(2025, 1, 2, 3, 4, 5, 0, time.Local)
	u := &user.User{ID: 4, Username: "202301010101", StudentID: "202301010101", Type: 1, PhoneNum: "139",
		ZFPassword: "z", YxyUid: "", OauthPassword: "o", CreateTime: created}
	users := &fakeUsers{openID: "open-1", found: u}

	w := serveWithSession(legacy.WeChatLogin(users), `{"code":"c"}`)

	want := legacyBody(gin.H{ // 冻结旧版 WeChatLogin 的响应字面量
		"user": gin.H{
			"id":        u.ID,
			"username":  u.Username,
			"studentID": u.StudentID,
			"bind": gin.H{
				"zf":    u.ZFPassword != "",
				"yxy":   u.YxyUid != "",
				"oauth": u.OauthPassword != "",
			},
			"userType":   u.Type,
			"phoneNum":   u.PhoneNum,
			"createTime": u.CreateTime,
		},
	})
	if w.Code != http.StatusOK || w.Body.String() != want {
		t.Fatalf("status %d body\n got %s\nwant %s", w.Code, w.Body.String(), want)
	}
	checkSessionCookie(t, w)

	users.found = nil
	if w := serveWithSession(legacy.WeChatLogin(users), `{"code":"c"}`); !strings.Contains(w.Body.String(), `"code":200503`) {
		t.Fatalf("unknown openID: %s", w.Body.String())
	}
} // 微信登录成功分支

// TestWeChatRegisterSuccessMatchesLegacy 覆盖 POST /api/user/create/student/wechat 的成功分支。
func TestWeChatRegisterSuccessMatchesLegacy(t *testing.T) {
	users := &fakeUsers{openID: "open-2"}
	themes := &fakeThemes{}

	w := serveWithSession(legacy.BindOrCreateStudentUserFromWechat(users, themes),
		`{"username":"abc","password":"secret1","studentID":"2023x1","idCardNumber":"33010x","email":"a@b.invalid","code":"c","type":0}`)

	if w.Code != http.StatusOK || w.Body.String() != legacyBody(nil) {
		t.Fatalf("status %d body %s", w.Code, w.Body.String())
	}
	cmd := users.register
	if cmd.Username != "ABC" || cmd.StudentID != "2023X1" || cmd.IDCardNumber != "33010X" || cmd.WechatOpenID == nil || *cmd.WechatOpenID != "open-2" {
		t.Fatalf("register command = %+v", cmd)
	}
	if len(themes.ensured) != 1 || themes.ensured[0] != "2023X1" {
		t.Fatalf("default theme permission for %v", themes.ensured)
	}
	checkSessionCookie(t, w)
} // 微信注册成功分支
