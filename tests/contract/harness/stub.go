package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

// StubCall 是外部服务桩收到的一次请求记录。
type StubCall struct {
	Method      string `json:"method"`
	Path        string `json:"path"`
	Query       string `json:"query"`
	ContentType string `json:"contentType"`
	Body        string `json:"body"`
	Matched     bool   `json:"matched"`
}

// Stub 是一侧专用的可编程外部服务桩（funnel、用户中心、易校园）。
type Stub struct {
	mu    sync.Mutex
	base  []StubRule
	rules []StubRule
	calls []StubCall
	srv   *http.Server
}

func startStub(port int) (*Stub, error) {
	s := &Stub{}
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return nil, err
	}
	s.srv = &http.Server{Handler: http.HandlerFunc(s.serve)}
	go func() { _ = s.srv.Serve(ln) }() // 后台运行桩服务
	return s, nil
} // 启动桩服务

func (s *Stub) program(rules []StubRule) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.base = append([]StubRule{}, rules...)
	s.rules = append([]StubRule{}, rules...)
} // 设置场景级桩响应规则

func (s *Stub) stepRules(rules []StubRule) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// 步骤级规则只作用于当前步骤，并优先于场景级规则。
	s.rules = append(append([]StubRule{}, rules...), s.base...)
} // 设置仅本步骤生效的规则

func (s *Stub) takeCalls() []StubCall {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.calls
	s.calls = nil
	return c
} // 取出并清空调用记录

func (s *Stub) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	call := StubCall{Method: r.Method, Path: r.URL.Path, Query: r.URL.RawQuery, ContentType: r.Header.Get("Content-Type"), Body: string(body)}
	s.mu.Lock()
	var rule *StubRule
	for i := range s.rules {
		rr := &s.rules[i]
		if (rr.Method == "" || strings.EqualFold(rr.Method, r.Method)) && rr.Path == r.URL.Path {
			rule = rr
			break
		}
	}
	call.Matched = rule != nil
	s.calls = append(s.calls, call)
	s.mu.Unlock()
	if rule == nil {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"code":404,"msg":"stub: no rule","data":null}`))
		return
	}
	if rule.Drop {
		if hj, ok := w.(http.Hijacker); ok {
			if conn, _, err := hj.Hijack(); err == nil {
				_ = conn.Close()
				return
			}
		}
	}
	if rule.DelayMs > 0 {
		time.Sleep(time.Duration(rule.DelayMs) * time.Millisecond)
	}
	for k, v := range rule.Headers {
		w.Header().Set(k, v)
	}
	status := rule.Status
	if status == 0 {
		status = http.StatusOK
	}
	var out []byte
	if rule.Raw != "" || rule.Body == nil {
		out = []byte(rule.Raw)
	} else {
		var err error
		out, err = json.Marshal(normalizeYAML(rule.Body))
		if err != nil {
			status = http.StatusInternalServerError
			out = []byte(err.Error())
		}
		if w.Header().Get("Content-Type") == "" {
			w.Header().Set("Content-Type", "application/json")
		}
	}
	w.WriteHeader(status)
	_, _ = w.Write(out)
} // 按规则响应并记录请求

func sortedCalls(c []StubCall) []StubCall {
	out := append([]StubCall{}, c...)
	sort.Slice(out, func(i, j int) bool {
		a, _ := json.Marshal(out[i])
		b, _ := json.Marshal(out[j])
		return string(a) < string(b)
	}) // 按序列化结果排序
	return out
} // 将调用记录转为与顺序无关的多重集合

// normalizeYAML 把 yaml 解码出的 map[string]any / []any 转成可 JSON 序列化的结构。
func normalizeYAML(v any) any {
	switch x := v.(type) {
	case map[string]any:
		m := map[string]any{}
		for k, vv := range x {
			m[k] = normalizeYAML(vv)
		}
		return m
	case map[any]any:
		m := map[string]any{}
		for k, vv := range x {
			m[fmt.Sprint(k)] = normalizeYAML(vv)
		}
		return m
	case []any:
		out := make([]any, len(x))
		for i, vv := range x {
			out[i] = normalizeYAML(vv)
		}
		return out
	}
	return v
} // 规范化 yaml 值
