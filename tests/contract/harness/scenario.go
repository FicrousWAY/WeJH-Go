package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"gopkg.in/yaml.v3"
)

// Suite 是一个场景文件，包含共享的桩配置与若干场景。
type Suite struct {
	Suite     string     `yaml:"suite"`
	Anchors   any        `yaml:"anchors"` // 仅用于定义 YAML 锚点，运行时忽略
	Stub      []StubRule `yaml:"stub"`
	Scenarios []Scenario `yaml:"scenarios"`
	File      string     `yaml:"-"`
}

// Scenario 是在全新夹具上执行的一组有序步骤。
type Scenario struct {
	ID      string     `yaml:"id"`
	Desc    string     `yaml:"desc"`
	Routes  []string   `yaml:"routes"`
	Seed    []string   `yaml:"seed"`
	Restart bool       `yaml:"restart"`
	Random  []string   `yaml:"random"` // 随机令牌字段名或 表.列
	Stub    []StubRule `yaml:"stub"`
	Steps   []Step     `yaml:"steps"`
}

// Step 是一次 HTTP 请求及其比较规则。
type Step struct {
	Name    string     `yaml:"name"`
	Actor   string     `yaml:"actor"`
	Login   *LoginSpec `yaml:"login"`
	Request Request    `yaml:"request"`
	Expect  *Expect    `yaml:"expect"`
	// Concurrent 是同时发出的一组请求（G-5）：每侧并发发送，响应按"状态 正文"排序后作为多重集比较，之后照常比较状态。
	Concurrent []Request `yaml:"concurrent"`
	// Change 声明经负责人批准的有意行为变更：两侧分别按 legacy/candidate 断言，不做逐字节与状态比较。
	Change    *ApprovedChange `yaml:"approvedChange"`
	Normalize []NormRule      `yaml:"normalize"`
	StubOrder string          `yaml:"stubOrder"`
	SQL       []string        `yaml:"sql"`
	Stub      []StubRule      `yaml:"stub"`
	SkipSide  bool            `yaml:"skipSideEffects"`
	// MaxSeconds 覆盖默认的单步停顿上限（如外部服务超时场景）；0 表示使用默认值。
	MaxSeconds int `yaml:"maxSeconds"`
	// Repeat 把同一步骤连续执行 N 次（每次都比较）；SleepMs 在设置桩规则后、发请求前等待（用于定时探活）。
	Repeat  int `yaml:"repeat"`
	SleepMs int `yaml:"sleepMs"`
	// ShutdownAfterMs>0 时，请求发出后经过该毫秒数向进程发送 SIGTERM，比较响应、退出状态与关停耗时；
	// 该步骤之后两侧进程已停止，因此它必须是场景的最后一步。
	ShutdownAfterMs int `yaml:"shutdownAfterMs"`
	// Parallel 让两侧同时设置规则、同时等待并并发发请求，用于依赖后台定时器（探活）的步骤。
	Parallel bool `yaml:"parallel"`
}

// LoginSpec 以密码登录方式为 actor 建立会话。
type LoginSpec struct {
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

// Request 描述发送给两侧进程的请求。
type Request struct {
	Method      string            `yaml:"method"`
	Path        string            `yaml:"path"`
	Query       string            `yaml:"query"`
	JSON        any               `yaml:"json"`
	Raw         *string           `yaml:"raw"`
	ContentType string            `yaml:"contentType"`
	Headers     map[string]string `yaml:"headers"`
	Multipart   *Multipart        `yaml:"multipart"`
}

// Multipart 描述 multipart/form-data 请求体。
type Multipart struct {
	Fields map[string]string `yaml:"fields"`
	Files  []FilePart        `yaml:"files"`
}

// FilePart 是 multipart 中的一个文件。
type FilePart struct {
	Field    string `yaml:"field"`
	Filename string `yaml:"filename"`
	Content  string `yaml:"content"`
	Fixture  string `yaml:"fixture"`
}

// Expect 是对参考侧结果的健全性断言，用于确认场景到达了预期分支。
type Expect struct {
	Status *int    `yaml:"status"`
	Code   *int    `yaml:"code"`
	Msg    *string `yaml:"msg"`
	// Contains 要求响应正文包含该子串（用于非信封响应，如文档页面）。
	Contains *string `yaml:"contains"`
}

// ApprovedChange 是一个经批准的有意行为变更步骤：冻结旧版按 Legacy 断言，候选按 Candidate 断言，
// 候选库再按 CandidateSQL 校验写入结果。ID 必须登记在批准清单（-approved）中。
type ApprovedChange struct {
	ID           string     `yaml:"id"`
	Legacy       *Expect    `yaml:"legacy"`
	Candidate    *Expect    `yaml:"candidate"`
	CandidateSQL []SQLCheck `yaml:"candidateSQL"`
}

// SQLCheck 在候选库执行查询，把结果各行（列以 | 连接）用换行连接后与 Want 比较。
type SQLCheck struct {
	Query string `yaml:"query"`
	Want  string `yaml:"want"`
}

// approvedIDs 是批准清单中的变更 ID（由 main 在加载场景前读入）。
var approvedIDs = map[string]bool{}

// NormRule 是针对具名字段的规范化规则。
type NormRule struct {
	Path string `yaml:"path"`
	Kind string `yaml:"kind"`
}

// StubRule 定义外部服务桩对某个请求的响应。
type StubRule struct {
	Method  string            `yaml:"method"`
	Path    string            `yaml:"path"`
	Status  int               `yaml:"status"`
	Body    any               `yaml:"body"`
	Raw     string            `yaml:"raw"`
	DelayMs int               `yaml:"delayMs"`
	Drop    bool              `yaml:"drop"` // 不返回响应，直接关闭连接（传输层错误分支）
	Headers map[string]string `yaml:"headers"`
}

func loadSuites(patterns []string) ([]*Suite, error) {
	var files []string
	for _, p := range patterns {
		m, err := filepath.Glob(p)
		if err != nil {
			return nil, err
		}
		files = append(files, m...)
	}
	sort.Strings(files)
	var suites []*Suite
	ids := map[string]string{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		s := &Suite{File: f}
		dec := yaml.NewDecoder(bytesReader(b))
		dec.KnownFields(true)
		if err := dec.Decode(s); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		for _, sc := range s.Scenarios {
			if prev, ok := ids[sc.ID]; ok {
				return nil, fmt.Errorf("duplicate scenario id %s in %s and %s", sc.ID, prev, f)
			}
			ids[sc.ID] = f
			if len(sc.Routes) == 0 {
				return nil, fmt.Errorf("%s: scenario %s lists no routes", f, sc.ID)
			}
			if err := checkApprovedChanges(sc); err != nil {
				return nil, fmt.Errorf("%s: scenario %s: %w", f, sc.ID, err)
			}
		}
		suites = append(suites, s)
	}
	if len(suites) == 0 {
		return nil, fmt.Errorf("no scenario files matched %v", patterns)
	}
	return suites, nil
} // 加载并校验场景文件

// checkApprovedChanges 校验变更步骤：ID 已登记、有候选断言、不与 expect 混用；
// 一旦出现变更步骤，两侧状态可能不同，此后的步骤必须都是变更步骤。
func checkApprovedChanges(sc Scenario) error {
	seen := false
	for i, st := range sc.Steps {
		if len(st.Concurrent) > 0 && (st.Login != nil || st.Request.Path != "" || st.Parallel || st.Repeat > 0 || st.Change != nil || st.ShutdownAfterMs > 0) {
			return fmt.Errorf("step %d: concurrent cannot be combined with login, request, parallel, repeat, approvedChange or shutdown", i+1)
		}
		if st.Change == nil {
			if seen {
				return fmt.Errorf("step %d follows an approvedChange step but is not one (state may differ between the sides)", i+1)
			}
			continue
		}
		seen = true
		c := st.Change
		if !approvedIDs[c.ID] {
			return fmt.Errorf("step %d: approvedChange id %q is not in the approved list", i+1, c.ID)
		}
		if c.Candidate == nil || c.Legacy == nil {
			return fmt.Errorf("step %d: approvedChange needs both legacy and candidate expectations", i+1)
		}
		if st.Expect != nil || st.Parallel || st.Repeat > 0 {
			return fmt.Errorf("step %d: approvedChange cannot be combined with expect, parallel or repeat", i+1)
		}
	}
	return nil
} // 校验经批准的变更步骤

func bytesReader(b []byte) *bytes.Reader {
	return bytes.NewReader(b)
} // 包装字节读取器
