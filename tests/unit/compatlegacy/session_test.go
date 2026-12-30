package compatlegacy_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"wejh-go/app/application/user"
	"wejh-go/app/compat/legacy"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

// sessionUsers 在 fakeUsers 的基础上按预设错误响应按主键查询。
type sessionUsers struct {
	fakeUsers
	err error
}

func (s *sessionUsers) GetByID(context.Context, int) (*user.User, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.found, nil
} // 返回预设用户或错误

// TestSessionSurvivesDatabaseErrors 校验 Q-007 的修复（D-057）：查询用户时数据库出错返回未登录但保留会话，
// 恢复后无需重新登录；用户确实不存在时才清除会话。
func TestSessionSurvivesDatabaseErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	users := &sessionUsers{fakeUsers: fakeUsers{openID: "o", found: &user.User{ID: 4, Type: user.Admin}}}
	r := gin.New()
	r.Use(legacy.ErrHandler(), sessions.Sessions("wejh-session", cookie.NewStore([]byte("test-secret"))))
	r.POST("/login", legacy.WeChatLogin(users))
	r.POST("/info", legacy.RequireLogin, legacy.GetUserInfo(users))
	r.GET("/admin", legacy.RequireAdmin(users), legacy.CheckAdmin)

	jar := "" // 浏览器当前保存的会话 Cookie
	call := func(method, path, code string) {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(`{"code":"c"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Cookie", jar)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if set := w.Header().Get("Set-Cookie"); set != "" {
			jar, _, _ = strings.Cut(set, ";")
		}
		if !strings.Contains(w.Body.String(), `"code":`+code+`,`) {
			t.Fatalf("%s: want code %s, got %s", path, code, w.Body.String())
		}
	} // 携带会话 Cookie 请求并校验业务码

	call(http.MethodPost, "/login", "1")
	users.err = errors.New("driver: bad connection")
	call(http.MethodPost, "/info", "200503")
	call(http.MethodGet, "/admin", "200503")
	users.err = nil
	call(http.MethodPost, "/info", "1")
	call(http.MethodGet, "/admin", "1")

	users.err = user.ErrNotFound
	call(http.MethodPost, "/info", "200503")
	users.err = nil
	call(http.MethodPost, "/info", "200503") // 会话已清除，同一 id 的用户再出现也需要重新登录
} // 会话只在用户不存在时清除
