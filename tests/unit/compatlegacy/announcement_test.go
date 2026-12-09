// 本测试包目录内的 conf/config.yaml 是测试夹具：config/config 在 init() 中读取工作目录下的 conf/config.yaml。
package compatlegacy

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"wejh-go/app/apiException"
	"wejh-go/app/application/announcement"
	"wejh-go/app/compat/legacy"
	"wejh-go/app/midwares"

	"github.com/gin-gonic/gin"
)

type call struct {
	op    string
	limit int
	cmd   any
}

// fakeService 记录每次调用并返回预设结果。
type fakeService struct {
	calls []call
	list  []announcement.Announcement
	err   error
}

func (f *fakeService) List(_ context.Context, limit int) ([]announcement.Announcement, error) {
	f.calls = append(f.calls, call{op: "List", limit: limit})
	return f.list, f.err
} // 记录列表调用

func (f *fakeService) Create(_ context.Context, cmd announcement.CreateCommand) error {
	f.calls = append(f.calls, call{op: "Create", cmd: cmd})
	return f.err
} // 记录创建调用

func (f *fakeService) Update(_ context.Context, cmd announcement.UpdateCommand) error {
	f.calls = append(f.calls, call{op: "Update", cmd: cmd})
	return f.err
} // 记录更新调用

func (f *fakeService) Delete(_ context.Context, id int) error {
	f.calls = append(f.calls, call{op: "Delete", cmd: id})
	return f.err
} // 记录删除调用

func serve(h gin.HandlerFunc, body string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(midwares.ErrHandler())
	r.POST("/x", h)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	return w
} // 以旧版错误中间件执行单个处理器

func TestAnnouncementAdapter(t *testing.T) {
	pt := time.Date(2024, 1, 2, 3, 4, 5, 0, time.FixedZone("CST", 8*3600))
	cases := []struct {
		name      string
		handler   func(announcement.Service) gin.HandlerFunc
		body      string
		list      []announcement.Announcement
		err       error
		wantBody  string
		wantCalls []call
	}{
		{"list rows", legacy.GetAnnouncement, "", []announcement.Announcement{{ID: 1, Title: "t", Content: "", PublishTime: pt}}, nil,
			`{"code":1,"data":[{"id":1,"title":"t","content":"","publishTime":"2024-01-02T03:04:05+08:00"}],"msg":"OK"}`, []call{{op: "List", limit: 20}}},
		{"list empty is []", legacy.GetAnnouncement, "", []announcement.Announcement{}, nil, `{"code":1,"data":[],"msg":"OK"}`, []call{{op: "List", limit: 20}}},
		{"list nil is null", legacy.GetAnnouncement, "", nil, nil, `{"code":1,"data":null,"msg":"OK"}`, []call{{op: "List", limit: 20}}},
		{"list error", legacy.GetAnnouncement, "", nil, errors.New("db"), `{"code":200500,"data":null,"msg":"系统异常，请稍后重试!"}`, []call{{op: "List", limit: 20}}},
		{"create bad json skips service", legacy.CreateAnnouncement, `{`, nil, nil, `{"code":200501,"data":null,"msg":"参数错误"}`, nil},
		{"create missing title skips service", legacy.CreateAnnouncement, `{"content":"c"}`, nil, nil, `{"code":200501,"data":null,"msg":"参数错误"}`, nil},
		{"create ok", legacy.CreateAnnouncement, `{"title":"t","content":"c"}`, nil, nil, `{"code":1,"data":null,"msg":"OK"}`,
			[]call{{op: "Create", cmd: announcement.CreateCommand{Title: "t", Content: "c"}}}},
		{"create api error passes through", legacy.CreateAnnouncement, `{"title":"t"}`, nil, apiException.NotAdmin, `{"code":200502,"data":null,"msg":"该用户无管理员权限"}`,
			[]call{{op: "Create", cmd: announcement.CreateCommand{Title: "t"}}}},
		{"create other error is server error", legacy.CreateAnnouncement, `{"title":"t"}`, nil, errors.New("x"), `{"code":200500,"data":null,"msg":"系统异常，请稍后重试!"}`,
			[]call{{op: "Create", cmd: announcement.CreateCommand{Title: "t"}}}},
		{"update error is param error", legacy.UpdateAnnouncement, `{"id":3,"title":"t"}`, nil, errors.New("x"), `{"code":200501,"data":null,"msg":"参数错误"}`,
			[]call{{op: "Update", cmd: announcement.UpdateCommand{ID: 3, Title: "t"}}}},
		{"update missing id skips service", legacy.UpdateAnnouncement, `{"title":"t"}`, nil, nil, `{"code":200501,"data":null,"msg":"参数错误"}`, nil},
		{"delete ok", legacy.DeleteAnnouncement, `{"id":7}`, nil, nil, `{"code":1,"data":null,"msg":"OK"}`, []call{{op: "Delete", cmd: 7}}},
		{"delete error is param error", legacy.DeleteAnnouncement, `{"id":7}`, nil, errors.New("x"), `{"code":200501,"data":null,"msg":"参数错误"}`, []call{{op: "Delete", cmd: 7}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := &fakeService{list: tc.list, err: tc.err}
			w := serve(tc.handler(f), tc.body)
			if w.Code != http.StatusOK {
				t.Fatalf("status %d", w.Code)
			}
			if got := w.Body.String(); got != tc.wantBody {
				t.Fatalf("body\n got %s\nwant %s", got, tc.wantBody)
			}
			if len(f.calls) != len(tc.wantCalls) {
				t.Fatalf("calls %+v want %+v", f.calls, tc.wantCalls)
			}
			for i := range f.calls {
				if f.calls[i] != tc.wantCalls[i] {
					t.Fatalf("call %d %+v want %+v", i, f.calls[i], tc.wantCalls[i])
				}
			}
		}) // 执行单个用例
	}
} // 校验公告适配器委托一次且错误映射与旧版一致
