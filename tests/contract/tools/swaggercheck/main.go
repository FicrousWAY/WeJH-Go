// Command swaggercheck 用真实响应检验生成的 Swagger 文档（Phase 6 计划第 3 节）。
//
// 输入为 swag 生成的 swagger.json 与 harness 的完整报告（-full-report）。对每个落在已文档化操作上的步骤，
// 取候选侧的实际响应：code==1 时按文档中 data 的模式校验类型与字段；code!=1 时要求错误码列在 x-error-codes 中；
// 非 JSON 响应要求文档声明了相应的 produces。文档中从未被实际响应验证到的成功模式与错误码列为"未验证"。
//
// usage: swaggercheck -spec doc/swagger/swagger.json -report <dir>/report.json[,<slow-dir>/report.json]
package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
)

// spec 是本工具用到的 Swagger 2.0 子集。
type spec struct {
	BasePath    string                                `json:"basePath"`
	Paths       map[string]map[string]json.RawMessage `json:"paths"`
	Definitions map[string]*schema                    `json:"definitions"`
}

// schema 是 Swagger 2.0 Schema Object 的子集。
type schema struct {
	Ref                  string             `json:"$ref"`
	Type                 string             `json:"type"`
	Format               string             `json:"format"`
	Items                *schema            `json:"items"`
	Properties           map[string]*schema `json:"properties"`
	AdditionalProperties json.RawMessage    `json:"additionalProperties"`
	AllOf                []*schema          `json:"allOf"`
	Nullable             bool               `json:"x-nullable"`
	Enum                 []any              `json:"enum"`
}

// operation 是 Swagger 2.0 Operation Object 的子集。
type operation struct {
	Produces   []string             `json:"produces"`
	Responses  map[string]*response `json:"responses"`
	ErrorCodes []int                `json:"x-error-codes"`
}

// response 是 Swagger 2.0 Response Object 的子集。
type response struct {
	Schema *schema `json:"schema"`
}

// report 与 stepResult 对应 harness 的报告格式。
type report struct {
	Results []stepResult `json:"results"`
}

// stepResult 是 harness 单步结果中本工具用到的字段。
type stepResult struct {
	Scenario string `json:"scenario"`
	Step     string `json:"step"`
	Method   string `json:"method"`
	Path     string `json:"path"`
	Pass     bool   `json:"pass"`
	Cand     struct {
		Status  int               `json:"status"`
		Headers map[string]string `json:"headers"`
		Body    string            `json:"body"`
	} `json:"cand"`
}

// opStat 汇总一个操作被验证的情况。
type opStat struct {
	key        string
	op         *operation
	successOK  int
	seenCodes  map[int]bool
	nonJSONOK  int
	emptyErr   int // 已文档化的 5xx 空正文
	stepsTotal int
}

func main() {
	specPath := flag.String("spec", "doc/swagger/swagger.json", "swag 生成的 swagger.json")
	routesPath := flag.String("routes", "", "routedump 输出（每行一个 JSON 路由）；给出时只做路由覆盖检查")
	helpers := flag.String("helpers", "GET /api/swagger/*any", "不属于业务路由、不要求文档的辅助路由（逗号分隔）")
	allowPath := flag.String("allow", "doc/refactor/swaggerUnverified.csv", "允许未验证项的清单（operation,item,reason），每项须写明理由")
	reportPath := flag.String("report", "", "harness -full-report 生成的 report.json，多个用逗号分隔（如主门禁与慢速套件）")
	flag.Parse()

	var sp spec
	mustLoad(*specPath, &sp)
	if *routesPath != "" {
		os.Exit(checkCoverage(sp, *routesPath, *helpers))
	} // 路由覆盖模式
	var rp report
	for _, p := range strings.Split(*reportPath, ",") {
		var one report
		mustLoad(p, &one)
		rp.Results = append(rp.Results, one.Results...)
	} // 合并多个报告的步骤结果

	stats := map[string]*opStat{}
	for p, methods := range sp.Paths {
		for m, raw := range methods {
			var op operation
			if err := json.Unmarshal(raw, &op); err != nil {
				fail("operation %s %s: %v", m, p, err)
			}
			key := strings.ToUpper(m) + " " + sp.BasePath + p
			stats[key] = &opStat{key: key, op: &op, seenCodes: map[int]bool{}}
		}
	} // 收集已文档化的操作

	var errs []string
	matched := 0
	for _, r := range rp.Results {
		st := stats[r.Method+" "+r.Path]
		if st == nil {
			continue
		}
		matched++
		st.stepsTotal++
		where := fmt.Sprintf("%s / %s (%s)", r.Scenario, r.Step, st.key)
		if r.Cand.Status <= 0 {
			continue // 没有 HTTP 响应（如关停超时时被切断的连接），不涉及文档内容
		}
		if !r.Pass {
			errs = append(errs, where+": step did not pass the behavior gate; its response cannot validate the docs")
			continue
		}
		resp := st.op.Responses[fmt.Sprint(r.Cand.Status)]
		if resp == nil {
			errs = append(errs, fmt.Sprintf("%s: HTTP status %d is not documented", where, r.Cand.Status))
			continue
		}
		if r.Cand.Status >= 500 && strings.TrimSpace(r.Cand.Body) == "" {
			st.emptyErr++
			continue // 已文档化的 5xx 空正文（旧版 panic），无正文可校验
		}
		ct := r.Cand.Headers["Content-Type"]
		var env map[string]any
		if err := json.Unmarshal([]byte(r.Cand.Body), &env); err != nil || env["code"] == nil {
			if !produces(st.op, ct) {
				errs = append(errs, fmt.Sprintf("%s: non-JSON response %q not declared in produces", where, ct))
				continue
			}
			st.nonJSONOK++
			continue
		}
		// 旧版经中止流程返回的业务错误正文是 JSON 信封，但 Content-Type 为 text/plain（见 doc/swagger/md/api.md），
		// 因此信封按正文判断；成功响应仍要求 application/json。
		code, _ := env["code"].(float64)
		if code != 1 {
			st.seenCodes[int(code)] = true
			if !containsInt(st.op.ErrorCodes, int(code)) {
				errs = append(errs, fmt.Sprintf("%s: business code %d missing from x-error-codes %v", where, int(code), st.op.ErrorCodes))
			}
			continue
		}
		if !strings.HasPrefix(ct, "application/json") {
			errs = append(errs, fmt.Sprintf("%s: success response has Content-Type %q, expected application/json", where, ct))
			continue
		}
		if resp.Schema == nil {
			errs = append(errs, where+": success response has no documented schema")
			continue
		}
		for _, e := range validate(sp, resp.Schema, env, "$") {
			errs = append(errs, where+": "+e)
		}
		st.successOK++
	} // 用实际响应逐步校验

	keys := make([]string, 0, len(stats))
	for k := range stats {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var unverified []string
	for _, k := range keys {
		st := stats[k]
		var missingCodes []string
		for _, c := range st.op.ErrorCodes {
			if !st.seenCodes[c] {
				missingCodes = append(missingCodes, fmt.Sprint(c))
			}
		}
		fmt.Printf("OP %s steps=%d successValidated=%d nonJSON=%d empty5xx=%d codesSeen=%v unverifiedCodes=[%s]\n",
			k, st.stepsTotal, st.successOK, st.nonJSONOK, st.emptyErr, sortedCodes(st.seenCodes), strings.Join(missingCodes, ","))
		if st.successOK == 0 && st.nonJSONOK == 0 {
			unverified = append(unverified, k+": success schema never validated")
		}
		for _, c := range missingCodes {
			unverified = append(unverified, k+": error code never observed: "+c)
		}
	} // 输出每个操作的验证情况

	allowed := loadAllow(*allowPath)
	used := map[string]bool{}
	for _, u := range unverified {
		if reason, ok := allowed[u]; ok {
			used[u] = true
			fmt.Println("ACCEPTED", u, "--", reason)
			continue
		}
		fmt.Println("UNVERIFIED", u)
		errs = append(errs, "unverified and not in the allowlist: "+u)
	}
	for k := range allowed {
		if !used[k] {
			errs = append(errs, "allowlist entry no longer needed (remove it): "+k)
		}
	}
	for _, e := range errs {
		fmt.Println("ERROR", e)
	}
	fmt.Printf("operations=%d matchedSteps=%d errors=%d unverified=%d\n", len(stats), matched, len(errs), len(unverified))
	if len(errs) > 0 {
		os.Exit(1)
	}
} // 校验文档并输出统计

// validate 按 schema 校验 JSON 值，返回全部不符之处。
func validate(sp spec, s *schema, v any, at string) []string {
	if s.Ref != "" {
		name := strings.TrimPrefix(s.Ref, "#/definitions/")
		d := sp.Definitions[name]
		if d == nil {
			return []string{at + ": unresolved $ref " + s.Ref}
		}
		return validate(sp, d, v, at)
	}
	if len(s.AllOf) > 0 {
		return validateAllOf(sp, s, v, at)
	}
	if v == nil {
		if s.Nullable || s.Type == "" {
			return nil
		}
		return []string{fmt.Sprintf("%s: null but documented as %s (mark x-nullable if legacy emits null)", at, s.Type)}
	}
	switch s.Type {
	case "", "object":
		obj, ok := v.(map[string]any)
		if !ok {
			if s.Type == "" {
				return nil
			}
			return []string{fmt.Sprintf("%s: expected object, got %T", at, v)}
		}
		if s.Properties == nil {
			return nil
		}
		var out []string
		for k, pv := range obj {
			ps, ok := s.Properties[k]
			if !ok {
				out = append(out, fmt.Sprintf("%s: undocumented field %q", at, k))
				continue
			}
			out = append(out, validate(sp, ps, pv, at+"."+k)...)
		}
		for k := range s.Properties {
			if _, ok := obj[k]; !ok {
				out = append(out, fmt.Sprintf("%s: documented field %q missing from the response", at, k))
			}
		}
		return out
	case "array":
		arr, ok := v.([]any)
		if !ok {
			return []string{fmt.Sprintf("%s: expected array, got %T", at, v)}
		}
		var out []string
		for i, item := range arr {
			if s.Items != nil {
				out = append(out, validate(sp, s.Items, item, fmt.Sprintf("%s[%d]", at, i))...)
			}
		}
		return out
	case "string":
		if _, ok := v.(string); !ok {
			return []string{fmt.Sprintf("%s: expected string, got %T", at, v)}
		}
	case "integer":
		f, ok := v.(float64)
		if !ok || f != math.Trunc(f) {
			return []string{fmt.Sprintf("%s: expected integer, got %v", at, v)}
		}
	case "number":
		if _, ok := v.(float64); !ok {
			return []string{fmt.Sprintf("%s: expected number, got %T", at, v)}
		}
	case "boolean":
		if _, ok := v.(bool); !ok {
			return []string{fmt.Sprintf("%s: expected boolean, got %T", at, v)}
		}
	default:
		return []string{fmt.Sprintf("%s: unsupported schema type %q", at, s.Type)}
	}
	return nil
} // 按模式校验值

// validateAllOf 合并 allOf 中各对象的属性后整体校验（swag 用 allOf 表达 Envelope{data=X}）。
func validateAllOf(sp spec, s *schema, v any, at string) []string {
	merged := &schema{Type: "object", Properties: map[string]*schema{}}
	for _, part := range s.AllOf {
		p := part
		if p.Ref != "" {
			p = sp.Definitions[strings.TrimPrefix(p.Ref, "#/definitions/")]
			if p == nil {
				return []string{at + ": unresolved $ref " + part.Ref}
			}
		}
		for k, ps := range p.Properties {
			merged.Properties[k] = ps
		}
	}
	return validate(sp, merged, v, at)
} // 校验 allOf 组合

// checkCoverage 比较文档操作与实际注册的路由：缺少文档或文档多出的操作都算失败，具名辅助路由除外。
func checkCoverage(sp spec, routesPath, helpers string) int {
	b, err := os.ReadFile(routesPath)
	if err != nil {
		fail("%v", err)
	}
	helper := map[string]bool{}
	for _, h := range strings.Split(helpers, ",") {
		if h = strings.TrimSpace(h); h != "" {
			helper[h] = true
		}
	}
	routes := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		var r struct{ Method, Path string }
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			fail("%s: %v", routesPath, err)
		}
		if k := r.Method + " " + r.Path; !helper[k] {
			routes[k] = true
		}
	}
	docs := map[string]bool{}
	for p, ops := range sp.Paths {
		for m := range ops {
			docs[strings.ToUpper(m)+" "+sp.BasePath+p] = true
		}
	}
	var missing, surplus []string
	for k := range routes {
		if !docs[k] {
			missing = append(missing, k)
		}
	}
	for k := range docs {
		if !routes[k] {
			surplus = append(surplus, k)
		}
	}
	sort.Strings(missing)
	sort.Strings(surplus)
	for _, k := range missing {
		fmt.Println("MISSING", k)
	}
	for _, k := range surplus {
		fmt.Println("SURPLUS", k)
	}
	fmt.Printf("coverage routes=%d documented=%d missing=%d surplus=%d\n", len(routes), len(docs), len(missing), len(surplus))
	if len(missing)+len(surplus) > 0 {
		return 1
	}
	return 0
} // 检查文档对业务路由的覆盖

// loadAllow 读取允许未验证项的清单，键为"操作: 项目"，值为理由；文件不存在时为空。
func loadAllow(path string) map[string]string {
	out := map[string]string{}
	b, err := os.ReadFile(path)
	if err != nil {
		return out
	}
	rows, err := csv.NewReader(strings.NewReader(string(b))).ReadAll()
	if err != nil {
		fail("%s: %v", path, err)
	}
	for i, r := range rows {
		if i == 0 {
			continue
		}
		if len(r) != 3 || strings.TrimSpace(r[2]) == "" {
			fail("%s line %d: need operation,item,reason with a non-empty reason", path, i+1)
		}
		out[r[0]+": "+r[1]] = r[2]
	}
	return out
} // 读取未验证项允许清单

// produces 判断操作是否声明了给定的响应类型。
func produces(op *operation, contentType string) bool {
	mt := strings.TrimSpace(strings.SplitN(contentType, ";", 2)[0])
	for _, p := range op.Produces {
		if p == mt {
			return true
		}
	}
	return false
} // 是否声明了该响应类型

// containsInt 判断切片中是否含有给定整数。
func containsInt(xs []int, x int) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
} // 是否包含

// sortedCodes 返回排序后的错误码列表。
func sortedCodes(m map[int]bool) []int {
	out := make([]int, 0, len(m))
	for c := range m {
		out = append(out, c)
	}
	sort.Ints(out)
	return out
} // 排序错误码

// mustLoad 读取 JSON 文件，失败时退出。
func mustLoad(path string, v any) {
	b, err := os.ReadFile(path)
	if err != nil {
		fail("%v", err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		fail("%s: %v", path, err)
	}
} // 读取 JSON 文件

// fail 输出错误并以 2 退出（输入错误，区别于文档不符的 1）。
func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "swaggercheck: "+format+"\n", args...)
	os.Exit(2)
} // 输入错误时退出
