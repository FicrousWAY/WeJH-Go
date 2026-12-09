package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Observed 是一侧对单个请求的完整观察结果。
type Observed struct {
	Status  int               `json:"status"`
	Headers map[string]string `json:"headers"`
	Cookies []CookieView      `json:"cookies"`
	Body    string            `json:"body"`
	Stub    []StubCall        `json:"stub"`
	// Shutdown 仅用于关停步骤：退出状态与取整到秒的关停耗时。
	Shutdown string `json:"shutdown,omitempty"`
}

// CookieView 是 Set-Cookie 的可比较属性；值只比较是否为空（含签名时间戳，不可逐字比较）。
type CookieView struct {
	Name     string    `json:"name"`
	Empty    bool      `json:"empty"`
	Path     string    `json:"path"`
	Domain   string    `json:"domain"`
	MaxAge   int       `json:"maxAge"`
	Expires  time.Time `json:"expires"`
	Secure   bool      `json:"secure"`
	HttpOnly bool      `json:"httpOnly"`
	SameSite int       `json:"sameSite"`
}

// timeTolerance 是两侧各自生成"当前时间"时允许的差异；仅用于具名时间字段与时间类型列。
const timeTolerance = 5 * time.Second

var ignoredHeaders = map[string]bool{"Date": true, "Content-Length": true, "Set-Cookie": true}

func observe(resp *http.Response, body []byte) Observed {
	o := Observed{Status: resp.StatusCode, Headers: map[string]string{}, Body: string(body)}
	for k, v := range resp.Header {
		if !ignoredHeaders[k] {
			o.Headers[k] = strings.Join(v, "\n")
		}
	}
	for _, c := range resp.Cookies() {
		o.Cookies = append(o.Cookies, CookieView{Name: c.Name, Empty: c.Value == "", Path: c.Path, Domain: c.Domain, MaxAge: c.MaxAge, Expires: c.Expires, Secure: c.Secure, HttpOnly: c.HttpOnly, SameSite: int(c.SameSite)})
	}
	return o
} // 从 HTTP 响应构造观察结果

func compareObserved(ref, cand Observed, rules []NormRule, stubOrder string) []string {
	var d []string
	if ref.Shutdown != cand.Shutdown {
		d = append(d, fmt.Sprintf("shutdown: ref %q cand %q", ref.Shutdown, cand.Shutdown))
	}
	if ref.Status != cand.Status {
		d = append(d, fmt.Sprintf("status: ref %d cand %d", ref.Status, cand.Status))
	}
	for _, k := range unionKeys(ref.Headers, cand.Headers) {
		rv, rok := ref.Headers[k]
		cv, cok := cand.Headers[k]
		if rok != cok || normalizeStr(rv, "header."+k, rules) != normalizeStr(cv, "header."+k, rules) {
			d = append(d, fmt.Sprintf("header %s: ref %q cand %q", k, rv, cv))
		}
	}
	if len(ref.Cookies) != len(cand.Cookies) {
		d = append(d, fmt.Sprintf("set-cookie count: ref %d cand %d", len(ref.Cookies), len(cand.Cookies)))
	} else {
		for i := range ref.Cookies {
			a, b := ref.Cookies[i], cand.Cookies[i]
			ea, eb := a.Expires, b.Expires
			a.Expires, b.Expires = time.Time{}, time.Time{}
			if a != b || ea.IsZero() != eb.IsZero() || absDur(ea.Sub(eb)) > timeTolerance {
				d = append(d, fmt.Sprintf("set-cookie[%d]: ref %+v cand %+v", i, ref.Cookies[i], cand.Cookies[i]))
			}
		}
	}
	rj, rerr := decodeJSON(ref.Body)
	cj, cerr := decodeJSON(cand.Body)
	if rerr == nil && cerr == nil {
		d = append(d, diffJSON("$", rj, cj, rules)...)
	} else if rerr == nil || cerr == nil || ref.Body != cand.Body {
		if !bodiesEqualByRule(ref.Body, cand.Body, rules) {
			d = append(d, fmt.Sprintf("body (non-JSON or JSON mismatch): ref %q cand %q", trunc(ref.Body), trunc(cand.Body)))
		}
	}
	rs, cs := ref.Stub, cand.Stub
	if stubOrder == "multiset" {
		rs, cs = sortedCalls(rs), sortedCalls(cs)
	}
	if len(rs) != len(cs) {
		d = append(d, fmt.Sprintf("external calls: ref %d cand %d: ref %+v cand %+v", len(rs), len(cs), rs, cs))
	} else {
		for i := range rs {
			if rs[i] != cs[i] {
				d = append(d, fmt.Sprintf("external call[%d]: ref %+v cand %+v", i, rs[i], cs[i]))
			}
		}
	}
	return d
} // 比较两侧对同一请求的观察结果

func decodeJSON(s string) (any, error) {
	dec := json.NewDecoder(bytes.NewReader([]byte(s)))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	if dec.More() {
		return nil, fmt.Errorf("trailing data")
	}
	return v, nil
} // 保留数字原始字面量解码 JSON

func ruleFor(path string, rules []NormRule) string {
	for _, r := range rules {
		if matchPath(r.Path, path) {
			return r.Kind
		}
	}
	return ""
} // 查找路径对应的规范化规则

func matchPath(pattern, path string) bool {
	pp := strings.Split(pattern, ".")
	ap := strings.Split(path, ".")
	if len(pp) != len(ap) {
		return false
	}
	for i := range pp {
		if pp[i] != "*" && pp[i] != ap[i] {
			return false
		}
	}
	return true
} // 点分路径通配匹配（* 匹配任意单段）

func diffJSON(path string, a, b any, rules []NormRule) []string {
	kind := ruleFor(path, rules)
	// 两侧取值完全相同（例如都为 null）时无需规范化；否则命名规则会把相同的非预期类型误报为差异。
	if kind != "" && reflect.DeepEqual(a, b) {
		return nil
	}
	switch kind {
	case "time":
		if ok, why := sameTime(a, b); !ok {
			return []string{fmt.Sprintf("%s (time rule): %s", path, why)}
		}
		return nil
	case "uuid":
		as, aok := a.(string)
		bs, bok := b.(string)
		if !aok || !bok || uuidRe.ReplaceAllString(as, "<uuid>") != uuidRe.ReplaceAllString(bs, "<uuid>") {
			return []string{fmt.Sprintf("%s (uuid rule): ref %v cand %v", path, a, b)}
		}
		return nil
	case "unordered":
		// 旧版通过遍历 Go map 构造数组，元素顺序本身不确定；按元素规范 JSON 排序后再逐项比较。
		x, xok := a.([]any)
		y, yok := b.([]any)
		if !xok || !yok {
			return []string{fmt.Sprintf("%s (unordered rule): ref %s cand %s", path, typeName(a), typeName(b))}
		}
		if len(x) != len(y) {
			return []string{fmt.Sprintf("%s: array length ref %d cand %d", path, len(x), len(y))}
		}
		xs, ys := sortByJSON(x), sortByJSON(y)
		var d []string
		for i := range xs {
			d = append(d, diffJSON(path+"."+strconv.Itoa(i), xs[i], ys[i], rules)...)
		}
		return d
	case "":
	default:
		return []string{fmt.Sprintf("%s: unknown normalization kind %q", path, kind)}
	}
	switch x := a.(type) {
	case map[string]any:
		y, ok := b.(map[string]any)
		if !ok {
			return []string{fmt.Sprintf("%s: type ref object cand %T", path, b)}
		}
		var d []string
		for _, k := range unionKeys(x, y) {
			av, aok := x[k]
			bv, bok := y[k]
			if aok != bok {
				d = append(d, fmt.Sprintf("%s.%s: key present ref=%v cand=%v", path, k, aok, bok))
				continue
			}
			d = append(d, diffJSON(path+"."+k, av, bv, rules)...)
		}
		return d
	case []any:
		y, ok := b.([]any)
		if !ok {
			return []string{fmt.Sprintf("%s: type ref array cand %s", path, typeName(b))}
		}
		if len(x) != len(y) {
			return []string{fmt.Sprintf("%s: array length ref %d cand %d", path, len(x), len(y))}
		}
		var d []string
		for i := range x {
			d = append(d, diffJSON(path+"."+strconv.Itoa(i), x[i], y[i], rules)...)
		}
		return d
	default:
		if typeName(a) != typeName(b) || fmt.Sprint(a) != fmt.Sprint(b) {
			return []string{fmt.Sprintf("%s: ref %s(%v) cand %s(%v)", path, typeName(a), a, typeName(b), b)}
		}
	}
	return nil
} // 结构化比较 JSON（区分缺失、null、空数组与数字字面量）

func typeName(v any) string {
	switch v.(type) {
	case nil:
		return "null"
	case map[string]any:
		return "object"
	case []any:
		return "array"
	case json.Number:
		return "number"
	case string:
		return "string"
	case bool:
		return "bool"
	}
	return fmt.Sprintf("%T", v)
} // JSON 值类型名

func sameTime(a, b any) (bool, string) {
	as, aok := a.(string)
	bs, bok := b.(string)
	if !aok || !bok {
		return false, fmt.Sprintf("non-string ref %v cand %v", a, b)
	}
	if as == bs {
		return true, ""
	}
	ta, err1 := time.Parse(time.RFC3339Nano, as)
	tb, err2 := time.Parse(time.RFC3339Nano, bs)
	if err1 != nil || err2 != nil {
		return false, fmt.Sprintf("unparseable ref %q cand %q", as, bs)
	}
	_, oa := ta.Zone()
	_, ob := tb.Zone()
	if oa != ob {
		return false, fmt.Sprintf("zone offset ref %q cand %q", as, bs)
	}
	if ta.IsZero() != tb.IsZero() || absDur(ta.Sub(tb)) > timeTolerance {
		return false, fmt.Sprintf("ref %q cand %q beyond %s", as, bs, timeTolerance)
	}
	return true, ""
} // 比较时间字符串（格式、时区与容差）

func normalizeStr(v, path string, rules []NormRule) string {
	if ruleFor(path, rules) == "uuid" {
		return uuidRe.ReplaceAllString(v, "<uuid>")
	}
	return v
} // 按规则规范化字符串

func bodiesEqualByRule(a, b string, rules []NormRule) bool {
	switch ruleFor("body", rules) {
	case "xlsx":
		return xlsxEqual(a, b)
	case "uuid":
		return uuidRe.ReplaceAllString(a, "<uuid>") == uuidRe.ReplaceAllString(b, "<uuid>")
	}
	return a == b
} // 非 JSON 响应体比较

func compareSnapshots(ref, cand *Snapshot) []string {
	var d []string
	for _, t := range unionKeys(ref.Tables, cand.Tables) {
		rt, rok := ref.Tables[t]
		ct, cok := cand.Tables[t]
		if rok != cok {
			d = append(d, fmt.Sprintf("table %s present ref=%v cand=%v", t, rok, cok))
			continue
		}
		if strings.Join(rt.Columns, ",") != strings.Join(ct.Columns, ",") {
			d = append(d, fmt.Sprintf("table %s columns ref %v cand %v", t, rt.Columns, ct.Columns))
			continue
		}
		if len(rt.Rows) != len(ct.Rows) {
			d = append(d, fmt.Sprintf("table %s rows ref %d cand %d", t, len(rt.Rows), len(ct.Rows)))
			continue
		}
		for i := range rt.Rows {
			for j := range rt.Columns {
				a, b := rt.Rows[i][j], ct.Rows[i][j]
				if (a == nil) != (b == nil) {
					d = append(d, fmt.Sprintf("%s[%d].%s: null ref=%v cand=%v", t, i, rt.Columns[j], a == nil, b == nil))
					continue
				}
				if a == nil || *a == *b {
					continue
				}
				if isTimeType(rt.Types[j]) && sameDBTime(*a, *b) {
					continue
				}
				d = append(d, fmt.Sprintf("%s[%d].%s: ref %q cand %q", t, i, rt.Columns[j], trunc(*a), trunc(*b)))
			}
		}
	}
	if len(ref.Redis) != len(cand.Redis) {
		d = append(d, fmt.Sprintf("redis keys ref %d cand %d: ref %v cand %v", len(ref.Redis), len(cand.Redis), redisKeys(ref.Redis), redisKeys(cand.Redis)))
	} else {
		for i := range ref.Redis {
			a, b := ref.Redis[i], cand.Redis[i]
			if a.Key != b.Key || a.Type != b.Type || a.Value != b.Value || !sameTTL(a.PTTL, b.PTTL) {
				d = append(d, fmt.Sprintf("redis[%d]: ref %+v cand %+v", i, a, b))
			}
		}
	}
	if len(d) > 0 && (len(ref.Redis) > 0 || len(cand.Redis) > 0) {
		d = append(d, "redis keys/pttl ref "+redisSummary(ref.Redis)+" cand "+redisSummary(cand.Redis))
	}
	if fmt.Sprint(ref.Files) != fmt.Sprint(cand.Files) {
		d = append(d, fmt.Sprintf("files: ref %+v cand %+v", ref.Files, cand.Files))
	}
	return d
} // 比较两侧副作用快照

func isTimeType(t string) bool {
	return t == "datetime" || t == "timestamp" || t == "date" || t == "time"
} // 判断是否时间类型列

func sameDBTime(a, b string) bool {
	const layout = "2006-01-02 15:04:05.999999"
	ta, err1 := time.Parse(layout, a)
	tb, err2 := time.Parse(layout, b)
	if err1 != nil || err2 != nil {
		return false
	}
	return absDur(ta.Sub(tb)) <= timeTolerance
} // 时间列在容差内视为相同

func sameTTL(a, b int64) bool {
	if a < 0 || b < 0 {
		return a == b
	}
	return absDur(time.Duration(a-b)*time.Millisecond) <= timeTolerance
} // 比较键剩余存活时间

func redisKeys(e []RedisEntry) []string {
	var out []string
	for _, x := range e {
		out = append(out, x.Key)
	}
	return out
} // 列出键名

func unionKeys[V any](a, b map[string]V) []string {
	m := map[string]bool{}
	for k := range a {
		m[k] = true
	}
	for k := range b {
		m[k] = true
	}
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
} // 合并两个映射的键

func absDur(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
} // 取绝对值

func trunc(s string) string {
	if len(s) > 600 {
		return s[:600] + "…"
	}
	return s
} // 截断长文本

func sortByJSON(v []any) []any {
	out := append([]any{}, v...)
	key := func(x any) string {
		b, _ := json.Marshal(x)
		return string(b)
	} // 计算元素排序键
	sort.SliceStable(out, func(i, j int) bool { return key(out[i]) < key(out[j]) }) // 按规范 JSON 排序
	return out
} // 返回按规范 JSON 排序的副本

func redisSummary(e []RedisEntry) string {
	var out []string
	for _, x := range e {
		out = append(out, fmt.Sprintf("%s(%d,%x)", x.Key, x.PTTL, sha256Short(x.Value)))
	}
	return "[" + strings.Join(out, " ") + "]"
} // 生成 Redis 键与剩余时间摘要

func sha256Short(s string) []byte {
	h := sha256.Sum256([]byte(s))
	return h[:4]
} // 计算值的短摘要
