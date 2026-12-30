package wechatClient

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestOpenID 校验请求参数、成功时取出 openID，以及微信返回错误码或无法解析的响应时报错。
func TestOpenID(t *testing.T) {
	var query, body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.RawQuery
		_, _ = w.Write([]byte(body))
	})) // 模拟微信接口
	defer srv.Close()
	c := New("app-id", "app-secret")
	c.endpoint = srv.URL

	body = `{"openid":"open-1","session_key":"k","unionid":"u"}`
	openID, err := c.OpenID("a b&c")
	if err != nil || openID != "open-1" {
		t.Fatalf("openid %q err %v", openID, err)
	}
	if want := "appid=app-id&grant_type=authorization_code&js_code=a+b%26c&secret=app-secret"; query != want {
		t.Fatalf("query %q, want %q", query, want)
	}
	for _, body = range []string{`{"errcode":40029,"errmsg":"invalid code"}`, `<html>`} {
		if _, err := c.OpenID("x"); err == nil {
			t.Fatalf("no error for %s", body)
		}
	}
} // 换取 openID
