package register

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// TestDocsEnabledFor 确认只有明确的 dev、test 开放文档，生产、未配置与未知值都不开放（D-050）。
func TestDocsEnabledFor(t *testing.T) {
	for env, want := range map[string]bool{"dev": true, "test": true, "prod": false, "": false, "staging": false, "PROD": false, "Dev": false} {
		if got := docsEnabledFor(env); got != want {
			t.Errorf("docsEnabledFor(%q) = %v, want %v", env, got, want)
		}
	}
} // 校验环境判断

// TestDocsDisabledWithoutConfig 确认配置未加载时（如 routedump）不开放且不 panic。
func TestDocsDisabledWithoutConfig(t *testing.T) {
	if docsEnabled() {
		t.Fatal("docs must stay disabled when no config is loaded")
	}
} // 校验未加载配置时的行为

// TestMountDocs 确认开放时 UI 与规范可访问，关闭时路径不存在。
func TestMountDocs(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, enabled := range []bool{true, false} {
		r := gin.New()
		mountDocs(r, enabled)
		for _, path := range []string{docsPath + "/doc.json", docsPath + "/index.html"} {
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
			want := http.StatusNotFound
			if enabled {
				want = http.StatusOK
			}
			if w.Code != want {
				t.Fatalf("enabled=%v GET %s: status %d, want %d", enabled, path, w.Code, want)
			}
			if enabled && path == docsPath+"/doc.json" && !strings.Contains(w.Body.String(), `"basePath": "/api"`) {
				t.Fatalf("doc.json does not contain the generated spec: %.200s", w.Body.String())
			}
		}
	}
} // 校验文档路由的挂载
