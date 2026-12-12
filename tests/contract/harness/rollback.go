package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// 回滚演练（Step 7.2）：候选与冻结旧版先后接入同一个数据库与同一个 Redis。
//   A 前进：候选（dbmigrate 建表、DML 账号）处理一组写请求，再执行一组读请求；
//   B 回滚：停止候选，旧版（root 账号、启动时 AutoMigrate）接入同一套数据，检查启动、表结构、启动时写入、
//     候选签发的会话是否仍有效、同一组读请求的响应是否逐字节一致，并做一组旧版写入；
//   C 再前进：停止旧版，候选重新启动（表结构版本检查必须通过），读取旧版写入的数据并与旧版的响应比较。

// rehearsalCheck 是演练中的一项检查结果。
type rehearsalCheck struct {
	Phase  string   `json:"phase"`
	Name   string   `json:"name"`
	Pass   bool     `json:"pass"`
	Detail []string `json:"detail,omitempty"`
}

// rehearsalReport 是回滚演练报告。
type rehearsalReport struct {
	RefBin  string           `json:"refBin"`
	CandBin string           `json:"candBin"`
	DB      string           `json:"database"`
	Checks  []rehearsalCheck `json:"checks"`
	Failed  int              `json:"failed"`
}

// rehearsalReq 是演练中的一次请求（actor 决定使用哪个会话 Cookie）。
type rehearsalReq struct {
	name  string
	actor string
	req   Request
	norm  []NormRule
}

// 演练的写请求与读请求。读请求在每次切换前后各执行一次并逐字节比较（时间字段按规则规范化）。
var (
	rehearsalLogins = []rehearsalReq{
		{name: "login student", actor: "student", req: Request{Method: "POST", Path: "/api/user/login", JSON: map[string]any{"username": "202301010101", "password": "stupass"}}},
		{name: "login admin", actor: "admin", req: Request{Method: "POST", Path: "/api/user/login", JSON: map[string]any{"username": "admin", "password": "adminpass"}}},
	}
	rehearsalCandWrites = []rehearsalReq{
		{name: "candidate creates a lesson", actor: "student", req: Request{Method: "POST", Path: "/api/func/lesson/create", JSON: map[string]any{"campus": "屏峰", "lessonName": "回滚前", "lessonPlace": "A", "sections": "1-2", "week": "1-16", "weekday": "1", "term": "上", "year": "2025"}}},
		{name: "candidate sets the theme preference", actor: "student", req: Request{Method: "POST", Path: "/api/user/theme", JSON: map[string]any{"theme": "dark"}}},
		{name: "candidate publishes an announcement", actor: "admin", req: Request{Method: "POST", Path: "/api/admin/announcement/create", JSON: map[string]any{"title": "回滚演练", "content": "candidate"}}},
		{name: "candidate applies for a supply", actor: "student", req: Request{Method: "POST", Path: "/api/func/supplies-borrow/borrow", JSON: map[string]any{"supplies_id": 7, "count": 1}}}, // 夹具中该学生尚未申请 7 号物资
	}
	rehearsalLegacyWrites = []rehearsalReq{
		{name: "legacy creates a lesson", actor: "student", req: Request{Method: "POST", Path: "/api/func/lesson/create", JSON: map[string]any{"campus": "朝晖", "lessonName": "回滚后", "lessonPlace": "B", "sections": "3-4", "week": "1-16", "weekday": "2", "term": "上", "year": "2025"}}},
		{name: "legacy publishes an announcement", actor: "admin", req: Request{Method: "POST", Path: "/api/admin/announcement/create", JSON: map[string]any{"title": "回滚后公告", "content": "legacy"}}},
	}
	rehearsalReads = []rehearsalReq{
		{name: "user info", actor: "student", req: Request{Method: "POST", Path: "/api/user/info"}},
		{name: "lessons", actor: "student", req: Request{Method: "POST", Path: "/api/func/lesson/get", JSON: map[string]any{"term": "上", "year": "2025"}}},
		{name: "user themes", actor: "student", req: Request{Method: "GET", Path: "/api/func/theme/get"}},
		{name: "own borrow records", actor: "student", req: Request{Method: "GET", Path: "/api/func/supplies-borrow/borrow", Query: "campus=2&status=1"}},
		{name: "announcements", actor: "", req: Request{Method: "POST", Path: "/api/announcement"}},
		{name: "system info", actor: "", req: Request{Method: "POST", Path: "/api/info"}, norm: []NormRule{{Path: "$.data.time", Kind: "time"}}},
		{name: "admin themes", actor: "admin", req: Request{Method: "GET", Path: "/api/admin/theme/get"}},
	}
)

// rehearseRollback 执行回滚演练并写出报告；返回进程退出码（0 为全部通过）。
func rehearseRollback(refBin, candBin, fixtures, work, out string, inf Infra) int {
	rep := &rehearsalReport{RefBin: refBin, CandBin: candBin, DB: "wejh_rollback"}
	check := func(phase, name string, detail []string) {
		rep.Checks = append(rep.Checks, rehearsalCheck{Phase: phase, Name: name, Pass: len(detail) == 0, Detail: detail})
		if len(detail) > 0 {
			rep.Failed++
		}
		status := "PASS"
		if len(detail) > 0 {
			status = "FAIL"
		}
		fmt.Printf("%s %s / %s\n", status, phase, name)
		for _, d := range detail {
			fmt.Println("   ", d)
		}
	} // 记录一项检查
	fatal := func(err error) int {
		fmt.Fprintln(os.Stderr, "FATAL:", err)
		check("setup", "fatal", []string{err.Error()})
		_ = writeRehearsal(out, rep)
		return 1
	} // 记录致命错误

	absWork, err := filepath.Abs(work)
	if err != nil {
		return fatal(err)
	}
	stubs := []StubRule{
		{Method: "POST", Path: "/funnel/student/zf/table", Body: map[string]any{"code": 200, "message": "ok", "data": map[string]any{"lessonsTable": []any{}}}},
		{Method: "POST", Path: "/uc/api/auth", Body: map[string]any{"code": 200, "msg": "ok", "data": nil}},
	}
	cand := &Side{Name: "cand", Bin: mustAbs(candBin), Port: 18082, DBName: rep.DB, RedisPort: 16380, StubPort: 19082,
		Work: filepath.Join(absWork, "rollback-cand"), ConfigFormat: "mygo", SchemaMode: "sql", Migrate: migrateBinPath}
	legacy := &Side{Name: "ref", Bin: mustAbs(refBin), Port: 18081, DBName: rep.DB, RedisPort: 16380, StubPort: 19081,
		Work: filepath.Join(absWork, "rollback-ref"), ConfigFormat: "legacy", SchemaMode: "automigrate"}

	// A：候选建表、播种、启动并写入。
	if err := cand.setup(inf); err != nil {
		return fatal(fmt.Errorf("candidate setup: %w", err))
	}
	for _, name := range []string{"base", "supplies", "themes"} {
		sqlText, err := renderFixture(filepath.Join(fixtures, name+".sql"))
		if err != nil {
			return fatal(err)
		}
		if err := cand.execSQL(sqlText); err != nil {
			return fatal(fmt.Errorf("seed %s: %w", name, err))
		}
	}
	if err := cand.start(stubs); err != nil {
		return fatal(err)
	}
	check("A forward", "candidate starts on the dbmigrate schema with the DML-only account", nil)
	check("A forward", "logins on the candidate", expectCodes(cand, rehearsalLogins, 1))
	check("A forward", "candidate writes", expectCodes(cand, rehearsalCandWrites, 1))
	readsA, err := doReads(cand)
	if err != nil {
		return fatal(err)
	}
	if exit, _ := cand.stop(); exit != "exit:0" {
		check("A forward", "candidate graceful stop", []string{exit})
	} else {
		check("A forward", "candidate graceful stop", nil)
	}
	schemaA, err := cand.schema()
	if err != nil {
		return fatal(err)
	}
	dataA, err := cand.snapshot()
	if err != nil {
		return fatal(err)
	}
	versionA, err := cand.queryText("SELECT version, dirty FROM schema_migrations")
	if err != nil {
		return fatal(err)
	}

	// B：回滚到冻结旧版。
	if err := legacy.attach(inf); err != nil {
		return fatal(fmt.Errorf("legacy attach: %w", err))
	}
	if err := legacy.start(stubs); err != nil {
		check("B rollback", "legacy starts on the candidate's database", []string{err.Error()})
		return finishRehearsal(out, rep)
	}
	check("B rollback", "legacy starts on the candidate's database", nil)
	schemaB, err := legacy.schema()
	if err != nil {
		return fatal(err)
	}
	check("B rollback", "legacy AutoMigrate leaves the business schema unchanged", diffMaps(schemaA, schemaB))
	dataB, err := legacy.snapshot()
	if err != nil {
		return fatal(err)
	}
	check("B rollback", "legacy startup writes no data", compareSnapshots(dataA, dataB))
	legacy.jars = cand.jars // 同一浏览器：沿用候选签发的会话 Cookie（Cookie 按主机保存，与端口无关）
	readsB, err := doReads(legacy)
	if err != nil {
		return fatal(err)
	}
	check("B rollback", "candidate-issued sessions stay valid and reads are byte-identical after rollback", compareReads(readsA, readsB))
	check("B rollback", "legacy reads see the candidate's writes", expectContains(readsB, map[string]string{
		"user info": `"username":"202301010101"`, "lessons": "回滚前", "announcements": "回滚演练", "own borrow records": `"name":"裙子"`}))
	check("B rollback", "legacy writes after rollback", expectCodes(legacy, rehearsalLegacyWrites, 1))
	readsB2, err := doReads(legacy)
	if err != nil {
		return fatal(err)
	}
	if exit, _ := legacy.stop(); exit != "exit:0" {
		check("B rollback", "legacy graceful stop", []string{exit})
	} else {
		check("B rollback", "legacy graceful stop", nil)
	}
	versionB, err := cand.queryText("SELECT version, dirty FROM schema_migrations")
	if err != nil {
		return fatal(err)
	}
	if versionB != versionA {
		check("B rollback", "schema_migrations untouched by legacy", []string{fmt.Sprintf("before %q after %q", versionA, versionB)})
	} else {
		check("B rollback", "schema_migrations untouched by legacy", nil)
	}
	schemaB2, err := cand.schema()
	if err != nil {
		return fatal(err)
	}
	dataB2, err := cand.snapshot()
	if err != nil {
		return fatal(err)
	}

	// C：再次前进到候选。
	if err := cand.start(stubs); err != nil {
		check("C roll forward", "candidate restarts (schema version check passes)", []string{err.Error()})
		return finishRehearsal(out, rep)
	}
	check("C roll forward", "candidate restarts (schema version check passes)", nil)
	check("C roll forward", "business schema unchanged since rollback", diffMaps(schemaB2, mustSchema(cand)))
	dataC, err := cand.snapshot()
	if err != nil {
		return fatal(err)
	}
	check("C roll forward", "candidate startup writes no data", compareSnapshots(dataB2, dataC))
	cand.jars = legacy.jars
	readsC, err := doReads(cand)
	if err != nil {
		return fatal(err)
	}
	check("C roll forward", "sessions stay valid and reads of legacy-written data are byte-identical", compareReads(readsB2, readsC))
	check("C roll forward", "candidate reads see the legacy writes", expectContains(readsC, map[string]string{
		"user info": `"username":"202301010101"`, "lessons": "回滚后", "announcements": "回滚后公告"}))
	if exit, _ := cand.stop(); exit != "exit:0" {
		check("C roll forward", "candidate graceful stop", []string{exit})
	} else {
		check("C roll forward", "candidate graceful stop", nil)
	}
	return finishRehearsal(out, rep)
} // 执行回滚演练

// expectCodes 依次发送请求并要求每个响应的业务码为 code。
func expectCodes(s *Side, reqs []rehearsalReq, code int) []string {
	var out []string
	for _, r := range reqs {
		o, err := send(s, r.actor, r.req)
		if err != nil {
			out = append(out, r.name+": "+err.Error())
			continue
		}
		want := code
		for _, f := range checkExpect(&Expect{Code: &want}, o) {
			out = append(out, r.name+": "+strings.Replace(f, "ref got", s.Name+" got", 1))
		}
	}
	return out
} // 发送请求并校验业务码

// doReads 执行全部读请求，返回各响应。
func doReads(s *Side) ([]Observed, error) {
	out := make([]Observed, 0, len(rehearsalReads))
	for _, r := range rehearsalReads {
		o, err := send(s, r.actor, r.req)
		if err != nil {
			return nil, fmt.Errorf("%s %s: %w", s.Name, r.name, err)
		}
		o.Stub = nil // 读请求不访问外部服务；探活调用与读请求无关
		out = append(out, o)
	}
	return out, nil
} // 执行读请求

// compareReads 逐个比较两次读请求的响应（含状态、头、Cookie 与正文），并确认响应都是成功的业务码。
func compareReads(before, after []Observed) []string {
	var out []string
	one := 1
	for i, r := range rehearsalReads {
		for _, d := range compareObserved(before[i], after[i], r.norm, "") {
			out = append(out, r.name+": "+d)
		}
		for _, f := range checkExpect(&Expect{Code: &one}, after[i]) {
			out = append(out, r.name+": "+f)
		}
	}
	return out
} // 比较切换前后的读响应

// expectContains 要求指定读请求的响应正文包含给定子串（证明读到了另一侧写入的数据，而不只是两侧都为空）。
func expectContains(reads []Observed, want map[string]string) []string {
	var out []string
	for i, r := range rehearsalReads {
		if sub, ok := want[r.name]; ok && !strings.Contains(reads[i].Body, sub) {
			out = append(out, fmt.Sprintf("%s: body does not contain %q: %.200s", r.name, sub, reads[i].Body))
		}
	}
	return out
} // 校验读到了对方写入的数据

// diffMaps 返回两份表结构描述的差异。
func diffMaps(a, b map[string]string) []string {
	var out []string
	for _, k := range unionKeys(a, b) {
		if a[k] != b[k] {
			out = append(out, fmt.Sprintf("%s: before %q after %q", k, a[k], b[k]))
		}
	}
	sort.Strings(out)
	return out
} // 比较表结构

// mustSchema 读取表结构，出错时返回包含错误的描述以便在差异中显示。
func mustSchema(s *Side) map[string]string {
	m, err := s.schema()
	if err != nil {
		return map[string]string{"<error>": err.Error()}
	}
	return m
} // 读取表结构

// finishRehearsal 写出报告并返回退出码。
func finishRehearsal(out string, rep *rehearsalReport) int {
	if err := writeRehearsal(out, rep); err != nil {
		fmt.Fprintln(os.Stderr, "write report:", err)
		return 1
	}
	fmt.Printf("rehearsal checks=%d failed=%d\n", len(rep.Checks), rep.Failed)
	if rep.Failed > 0 {
		return 1
	}
	return 0
} // 写出报告并返回结果

// writeRehearsal 把报告写入 out/rehearsal.json。
func writeRehearsal(out string, rep *rehearsalReport) error {
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(out, "rehearsal.json"), b, 0o644)
} // 写出演练报告
