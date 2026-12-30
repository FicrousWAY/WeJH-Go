package httpclient

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// TestSessionCarriesCookiesAndReusesConnection 校验同一 Session 会带上对方设置的 Cookie（同名取新值）、连接被复用、不跟随重定向。
func TestSessionCarriesCookiesAndReusesConnection(t *testing.T) {
	var cookies, remotes []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookies = append(cookies, r.Header.Get("Cookie"))
		remotes = append(remotes, r.RemoteAddr)
		http.SetCookie(w, &http.Cookie{Name: "id", Value: []string{"a", "b", "c"}[len(cookies)-1]})
		if len(cookies) == 3 {
			w.Header().Set("Location", "/elsewhere")
			w.WriteHeader(http.StatusFound)
		}
		_, _ = w.Write([]byte(`{"code":200}`))
	})) // 记录 Cookie 与来源连接
	defer srv.Close()

	var s Session
	for i := 0; i < 3; i++ {
		var out struct{ Code int }
		if err := s.PostForm(srv.URL, url.Values{"k": {"v"}}, &out); err != nil || out.Code != 200 {
			t.Fatalf("request %d: %+v %v", i, out, err)
		}
	}
	if got := strings.Join(cookies, "|"); got != "|id=a|id=b" {
		t.Fatalf("cookies %q", got)
	}
	if remotes[0] != remotes[1] || remotes[1] != remotes[2] {
		t.Fatalf("connections not reused: %v", remotes)
	}
} // Cookie 传递与连接复用

// TestErrorsHideTheURL 校验传输失败时返回的错误不含请求地址（其中可能有账号信息）。
func TestErrorsHideTheURL(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	var s Session
	err := s.Get(srv.URL+"/x?uid=secret-uid", &struct{}{})
	var urlErr *url.Error
	if err == nil || errors.As(err, &urlErr) || strings.Contains(err.Error(), "secret-uid") {
		t.Fatalf("err = %v", err)
	}
} // 错误不含地址
