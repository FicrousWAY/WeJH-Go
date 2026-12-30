// Command contractharness 在隔离夹具上并排运行冻结的旧版二进制与候选二进制，比较每个请求的
// HTTP 结果、Cookie、数据库、Redis、上传文件与外部调用轨迹。
package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"text/template"
	"time"
)

// keepAll 为 true 时报告保留全部步骤（-full-report）。
var keepAll bool

// refConfigFormat / candConfigFormat 是两侧写入的配置格式。
var refConfigFormat, candConfigFormat string

// candSchemaMode / migrateBinPath 决定候选侧如何建表。
var candSchemaMode, migrateBinPath string

// stepStallLimit 是单步（两侧请求加快照）允许的最长墙钟时间；超过说明宿主休眠或虚拟机卡顿，
// 时钟跳变会污染 TTL/时间比较，此时整次运行判为环境无效（退出码 3），既不算通过也不算行为差异。
const stepStallLimit = 20 * time.Second

// clockJumpLimit 是墙钟比单调时钟多走的容许量。macOS 休眠（含 Maintenance Sleep）期间单调时钟不前进而墙钟前进，
// 只看单调耗时会漏判（H-1，D-040）；两者之差超过该值即判为宿主休眠，整次运行判为环境无效。
const clockJumpLimit = 2 * time.Second

// stallProblem 判断一段耗时是否受宿主卡顿或休眠影响，返回问题描述（无问题时为空）。
// mono 为单调时钟耗时，wall 为墙钟耗时（time.Time.Round(0) 去掉单调读数后相减）。
func stallProblem(mono, wall, limit time.Duration) string {
	if drift := wall - mono; drift > clockJumpLimit || drift < -clockJumpLimit {
		return fmt.Sprintf("wall clock moved %s while the monotonic clock moved %s (host sleep or clock jump)", wall.Round(time.Millisecond), mono.Round(time.Millisecond))
	}
	if mono > limit {
		return fmt.Sprintf("took %s (limit %s)", mono.Round(time.Millisecond), limit)
	}
	return ""
} // 判断宿主卡顿或休眠

// elapsed 返回自 began 起的单调耗时与墙钟耗时。
func elapsed(began time.Time) (mono, wall time.Duration) {
	now := time.Now()
	return now.Sub(began), now.Round(0).Sub(began.Round(0))
} // 计算单调与墙钟耗时

// fixtureEncryptKey 必须与 fixtures/base.sql 中 configs.encryptKey 的值一致。
const fixtureEncryptKey = "contractfixture1"

// StepResult 是一个步骤的比较结果。
type StepResult struct {
	Scenario string   `json:"scenario"`
	Step     string   `json:"step"`
	Method   string   `json:"method,omitempty"` // 请求方法（仅报告用，供 swaggercheck 匹配文档操作）
	Path     string   `json:"path,omitempty"`   // 请求路径，不含查询串（仅报告用）
	Pass     bool     `json:"pass"`
	Diffs    []string `json:"diffs,omitempty"`
	Expect   []string `json:"expectFailures,omitempty"`
	Change   string   `json:"approvedChange,omitempty"` // 经批准的有意行为变更 ID（本步不做两侧比较）
	Ref      Observed `json:"ref"`
	Cand     Observed `json:"cand"`
	Stopped  bool     `json:"stopped,omitempty"` // 本步骤已关停两侧进程
}

// Report 是一次完整运行的汇总。
type Report struct {
	StartedAt     string   `json:"startedAt"`
	RefBin        string   `json:"refBin"`
	CandBin       string   `json:"candBin"`
	Scenarios     int      `json:"scenarios"`
	Steps         int      `json:"steps"`
	Failed        int      `json:"failedSteps"`
	Lifecycle     []string `json:"lifecycleDiffs"`
	Covered       []string `json:"coveredRoutes"`
	Uncovered     []string `json:"uncoveredRoutes"`
	UnknownRoutes []string `json:"unknownRouteRefs"`
	// Results 默认只含未通过的步骤（含两侧完整观察结果）；-full-report 时含全部步骤。
	Results         []StepResult `json:"results"`
	PassedSteps     int          `json:"passedSteps"`
	ChangeSteps     int          `json:"approvedChangeSteps"`
	FatalError      string       `json:"fatalError,omitempty"`
	EnvInvalid      []string     `json:"environmentInvalid,omitempty"`
	CoverageEnforce bool         `json:"coverageEnforced"`
	SessionDriver   string       `json:"sessionDriver"`
	ProbeDuration   string       `json:"probeDuration"`
}

func main() {
	refBin := flag.String("ref", "", "冻结旧版二进制路径")
	candBin := flag.String("cand", "", "候选二进制路径")
	scen := flag.String("scenarios", "tests/contract/scenarios/*.yaml", "场景文件 glob（逗号分隔）")
	fixtures := flag.String("fixtures", "tests/contract/fixtures", "夹具 SQL 目录")
	contracts := flag.String("contracts", "doc/refactor/routeContracts.json", "路由清单")
	out := flag.String("out", "", "报告输出目录")
	work := flag.String("work", ".refactor/contract-work", "运行时工作目录")
	filter := flag.String("filter", "", "按场景 ID 过滤的正则")
	full := flag.Bool("require-full-coverage", false, "要求覆盖全部路由")
	fullReport := flag.Bool("full-report", false, "报告中保留全部步骤的完整观察结果（默认只保留未通过的步骤）")
	mysqlAddr := flag.String("mysql", "127.0.0.1:13306", "MySQL 地址")
	mysqlPass := flag.String("mysql-pass", "contract", "MySQL root 口令")
	sessionDriver := flag.String("session-driver", "redis", "被测进程的 session.driver（redis 或 memory）")
	probeDuration := flag.String("probe-duration", "1h", "被测进程的 zfCircuit.duration（熔断探活周期）")
	refConfig := flag.String("ref-config", "legacy", "参考侧配置格式（legacy 或 mygo）")
	candConfig := flag.String("cand-config", "mygo", "候选侧配置格式（legacy 或 mygo；Step 3.2b 起为 mygo）")
	candSchema := flag.String("cand-schema", "sql", "候选侧建表方式（automigrate 或 sql；Step 4.2 起为 sql）")
	migrateBin := flag.String("dbmigrate", ".refactor/bin/dbmigrate", "dbmigrate 二进制（cand-schema=sql 时使用）")
	rehearse := flag.Bool("rehearse-rollback", false, "执行回滚演练（Step 7.2）：候选、冻结旧版、候选先后接入同一数据库与 Redis")
	bench := flag.String("bench", "", "性能基准：值为结果标签，测量 -cand 指定的二进制（配置格式与建表方式取自 -cand-config、-cand-schema）")
	benchUsers := flag.Int("bench-users", 50000, "性能基准的用户数（其他大表按比例生成）")
	benchSeq := flag.Int("bench-seq", 40, "性能基准每个接口的顺序请求数")
	benchConc := flag.Int("bench-conc", 32, "性能基准的并发数")
	benchTotal := flag.Int("bench-total", 480, "性能基准每个接口的并发请求总数")
	benchFilter := flag.String("bench-filter", "", "只测量名称包含该子串的接口")
	instance := flag.Int("instance", 0, "并行实例编号：与其他实例使用不同的端口、数据库、Redis 与工作目录")
	shards := flag.Int("shards", 1, "把场景分成若干份并行运行（各用一个实例），再合并为一份报告")
	shard := flag.String("shard", "", "只运行第 i 份场景，格式 i/n（由 -shards 启动的子进程使用）")
	approvedSchemaPath := flag.String("approved-schema", "doc/refactor/approvedSchema.csv", "经批准只在候选侧存在的索引清单（key,decision,summary）")
	approved := flag.String("approved", "doc/refactor/approvedChanges.csv", "经批准的有意行为变更清单（id,decision,summary）")
	flag.Parse()
	if *bench != "" && *candBin != "" && *out != "" {
		migrateBinPath = mustAbs(*migrateBin)
		os.Exit(runBench(*bench, *candBin, *candConfig, *candSchema, *fixtures, *work, *out, benchOptions{Users: *benchUsers, Seq: *benchSeq, Conc: *benchConc, ConcTotal: *benchTotal, Filter: *benchFilter},
			Infra{MySQLAddr: *mysqlAddr, MySQLPass: *mysqlPass, SessionDriver: *sessionDriver, ProbeDuration: *probeDuration}))
	}
	if *refBin == "" || *candBin == "" || *out == "" {
		fmt.Fprintln(os.Stderr, "-ref, -cand and -out are required")
		os.Exit(2)
	}
	if *shards > 1 && *shard == "" {
		os.Exit(runShards(*shards, *out, *contracts, *full))
	}
	inf := Infra{MySQLAddr: *mysqlAddr, MySQLPass: *mysqlPass, SessionDriver: *sessionDriver, ProbeDuration: *probeDuration, Instance: *instance}
	if *shard != "" {
		if _, err := fmt.Sscanf(*shard, "%d/%d", &inf.Shard, &inf.Shards); err != nil {
			fmt.Fprintln(os.Stderr, "invalid -shard:", *shard)
			os.Exit(2)
		}
	}
	rep := &Report{StartedAt: time.Now().Format(time.RFC3339), RefBin: *refBin, CandBin: *candBin, CoverageEnforce: *full, SessionDriver: *sessionDriver, ProbeDuration: *probeDuration}
	keepAll = *fullReport
	if *rehearse {
		candSchemaMode, migrateBinPath = *candSchema, mustAbs(*migrateBin)
		os.Exit(rehearseRollback(*refBin, *candBin, *fixtures, *work, *out, Infra{MySQLAddr: *mysqlAddr, MySQLPass: *mysqlPass, SessionDriver: *sessionDriver, ProbeDuration: *probeDuration}))
	}
	for path, into := range map[string]map[string]bool{*approved: approvedIDs, *approvedSchemaPath: approvedSchema} {
		if err := loadApproved(path, into); err != nil {
			fmt.Fprintln(os.Stderr, "approved list:", err)
			os.Exit(2)
		}
	}
	refConfigFormat, candConfigFormat = *refConfig, *candConfig
	candSchemaMode, migrateBinPath = *candSchema, mustAbs(*migrateBin)
	code := run(rep, *refBin, *candBin, *scen, *fixtures, *contracts, *work, *filter, *full, inf)
	if err := writeReport(*out, rep); err != nil {
		fmt.Fprintln(os.Stderr, "write report:", err)
		code = 1
	}
	os.Exit(code)
} // 解析参数、执行并写出报告

func run(rep *Report, refBin, candBin, scen, fixtures, contracts, work, filter string, full bool, inf Infra) int {
	fail := func(err error) int {
		rep.FatalError = err.Error()
		fmt.Fprintln(os.Stderr, "FATAL:", err)
		return 1
	} // 记录致命错误
	suites, err := loadSuites(strings.Split(scen, ","))
	if err != nil {
		return fail(err)
	}
	runBegan := time.Now()
	var re *regexp.Regexp
	if filter != "" {
		re = regexp.MustCompile(filter)
	}
	absWork, _ := filepath.Abs(work)
	ref := &Side{Name: "ref", Bin: mustAbs(refBin), Port: 18081, DBName: "wejh_contract_ref", RedisPort: 16379, StubPort: 19081, Work: filepath.Join(absWork, "ref"), ConfigFormat: refConfigFormat, SchemaMode: "automigrate"}
	cand := &Side{Name: "cand", Bin: mustAbs(candBin), Port: 18082, DBName: "wejh_contract_cand", RedisPort: 16380, StubPort: 19082, Work: filepath.Join(absWork, "cand"), ConfigFormat: candConfigFormat, SchemaMode: candSchemaMode, Migrate: migrateBinPath}
	for _, s := range []*Side{ref, cand} {
		s.useInstance(inf.Instance, absWork)
	}
	sides := []*Side{ref, cand}
	for _, s := range sides {
		if err := s.setup(inf); err != nil {
			return fail(fmt.Errorf("%s setup: %w", s.Name, err))
		}
	}
	started := false
	startBoth := func(base []StubRule) error {
		for _, s := range sides {
			if err := s.start(base); err != nil {
				return err
			}
		}
		// 等待启动时的熔断探活请求完成（配置了 1 个 API × 2 种登录方式）。
		deadline := time.Now().Add(10 * time.Second)
		var calls [2][]StubCall
		for i, s := range sides {
			for time.Now().Before(deadline) {
				s.stub.mu.Lock()
				n := len(s.stub.calls)
				s.stub.mu.Unlock()
				if n >= 2 {
					break
				}
				time.Sleep(50 * time.Millisecond)
			}
			time.Sleep(200 * time.Millisecond)
			calls[i] = s.stub.takeCalls()
		}
		if d := compareCalls(sortedCalls(calls[0]), sortedCalls(calls[1])); d != "" {
			rep.Lifecycle = append(rep.Lifecycle, "startup external calls: "+d)
		}
		rs, err1 := ref.schema()
		cs, err2 := cand.schema()
		if err1 != nil || err2 != nil {
			return fmt.Errorf("schema read: %v %v", err1, err2)
		}
		for _, d := range schemaDiffs(rs, cs) {
			rep.Lifecycle = append(rep.Lifecycle, "schema "+d)
		}
		started = true
		return nil
	} // 启动两侧进程并比较启动副作用
	stopBoth := func() {
		if !started {
			return
		}
		r1, _ := ref.stop()
		r2, _ := cand.stop()
		if r1 != r2 {
			rep.Lifecycle = append(rep.Lifecycle, fmt.Sprintf("shutdown: ref %s cand %s", r1, r2))
		}
		started = false
	} // 停止两侧进程并比较退出结果
	defer stopBoth()

	covered := map[string]bool{}
	mine := shardScenarios(suites, re, inf.Shard, inf.Shards)
	for _, su := range suites {
		for _, sc := range su.Scenarios {
			if !mine[sc.ID] {
				continue
			}
			base := append(append([]StubRule{}, su.Stub...), sc.Stub...)
			if !started || sc.Restart {
				stopBoth()
				for _, s := range sides {
					if err := s.truncateAll(); err != nil {
						return fail(err)
					}
				}
				if err := startBoth(base); err != nil {
					return fail(err)
				}
			}
			for _, s := range sides {
				if err := s.truncateAll(); err != nil {
					return fail(err)
				}
				s.stub.program(base)
				s.stub.takeCalls()
				s.canon = newCanon(sc.Random)
				for _, name := range sc.Seed {
					sqlText, err := renderFixture(filepath.Join(fixtures, name+".sql"))
					if err != nil {
						return fail(fmt.Errorf("%s seed %s: %w", sc.ID, name, err))
					}
					if err := s.execSQL(sqlText); err != nil {
						return fail(fmt.Errorf("%s seed %s on %s: %w", sc.ID, name, s.Name, err))
					}
				}
				if err := s.rdb.FlushAll(ctxBG).Err(); err != nil {
					return fail(err)
				}
			}
			rep.Scenarios++
			for _, r := range sc.Routes {
				covered[r] = true
			}
			for i, st := range sc.Steps {
				reps := st.Repeat
				if reps < 1 {
					reps = 1
				}
				for r := 0; r < reps; r++ {
					began := time.Now()
					one := st
					if reps > 1 {
						one.Name = fmt.Sprintf("%s #%d", st.Name, r+1)
					}
					res, err := runStep(sc, i, one, ref, cand)
					if err != nil {
						return fail(fmt.Errorf("%s step %d: %w", sc.ID, i, err))
					}
					if res.Stopped {
						started = false
					}
					limit := stepStallLimit
					if st.MaxSeconds > 0 {
						limit = time.Duration(st.MaxSeconds) * time.Second
					}
					mono, wall := elapsed(began)
					if p := stallProblem(mono, wall, limit); p != "" {
						rep.EnvInvalid = append(rep.EnvInvalid, fmt.Sprintf("%s / %s %s", sc.ID, res.Step, p))
					}
					rep.Steps++
					if !res.Pass {
						rep.Failed++
						fmt.Printf("FAIL %s / %s\n", res.Scenario, res.Step)
						for _, d := range append(res.Expect, res.Diffs...) {
							fmt.Println("   ", d)
						}
					}
					if res.Pass {
						rep.PassedSteps++
					}
					if res.Change != "" {
						rep.ChangeSteps++
					}
					if !res.Pass || keepAll {
						rep.Results = append(rep.Results, res)
					}
				}
			}
		}
	}
	stopBoth()

	known := map[string]bool{}
	var routes []struct{ Method, Path string }
	b, err := os.ReadFile(contracts)
	if err != nil {
		return fail(err)
	}
	if err := json.Unmarshal(b, &routes); err != nil {
		return fail(err)
	}
	for _, r := range routes {
		k := r.Method + " " + r.Path
		known[k] = true
		if covered[k] {
			rep.Covered = append(rep.Covered, k)
		} else {
			rep.Uncovered = append(rep.Uncovered, k)
		}
	}
	for k := range covered {
		if !known[k] && !strings.HasPrefix(k, "ENGINE ") {
			rep.UnknownRoutes = append(rep.UnknownRoutes, k)
		}
	}
	sort.Strings(rep.UnknownRoutes)
	fmt.Printf("scenarios=%d steps=%d failed=%d lifecycleDiffs=%d covered=%d/%d unknownRouteRefs=%d approvedChangeSteps=%d\n",
		rep.Scenarios, rep.Steps, rep.Failed, len(rep.Lifecycle), len(rep.Covered), len(routes), len(rep.UnknownRoutes), rep.ChangeSteps)
	for _, l := range rep.Lifecycle {
		fmt.Println("LIFECYCLE", l)
	}
	if mono, wall := elapsed(runBegan); wall-mono > clockJumpLimit || mono-wall > clockJumpLimit {
		rep.EnvInvalid = append(rep.EnvInvalid, "whole run: "+stallProblem(mono, wall, mono+time.Hour)) // 步骤之间的休眠也会被发现
	}
	for _, e := range rep.EnvInvalid {
		fmt.Println("ENVIRONMENT INVALID", e)
	}
	if len(rep.EnvInvalid) > 0 {
		return 3
	}
	if rep.Failed > 0 || len(rep.Lifecycle) > 0 || len(rep.UnknownRoutes) > 0 || (full && len(rep.Uncovered) > 0) {
		return 1
	}
	return 0
} // 执行全部场景并汇总

func runStep(sc Scenario, idx int, st Step, ref, cand *Side) (StepResult, error) {
	name := st.Name
	if name == "" {
		name = fmt.Sprintf("step%d", idx+1)
	}
	res := StepResult{Scenario: sc.ID, Step: name}
	req := st.Request
	if st.Login != nil {
		req = Request{Method: "POST", Path: "/api/user/login", JSON: map[string]any{"username": st.Login.Username, "password": st.Login.Password}}
	}
	res.Method, res.Path = req.Method, strings.SplitN(req.Path, "?", 2)[0]
	if len(st.Concurrent) > 0 {
		res.Method, res.Path = "CONCURRENT", st.Concurrent[0].Path // 聚合结果不是单个响应，不参与文档校验
	}
	var obs [2]Observed
	if st.Parallel {
		if err := runParallel(st, req, ref, cand, &obs); err != nil {
			return res, err
		}
	}
	for i, s := range []*Side{ref, cand} {
		if st.Parallel {
			break
		}
		for _, raw := range st.SQL {
			q, err := renderTemplate("step-sql", raw)
			if err != nil {
				return res, err
			}
			if err := s.execSQL(q); err != nil {
				return res, fmt.Errorf("%s step sql: %w", s.Name, err)
			}
		}
		s.stub.stepRules(st.Stub)
		if st.SleepMs > 0 {
			time.Sleep(time.Duration(st.SleepMs) * time.Millisecond)
		}
		var o Observed
		var err error
		if len(st.Concurrent) > 0 {
			var each []Observed
			o, each, err = sendConcurrent(s, st.Actor, st.Concurrent)
			if err == nil && s == ref {
				for k, e := range each {
					for _, f := range checkExpect(st.Expect, e) {
						res.Expect = append(res.Expect, fmt.Sprintf("request %d: %s", k+1, f))
					}
				}
			}
		} else if st.ShutdownAfterMs > 0 {
			o, err = sendDuringShutdown(s, st.Actor, req, time.Duration(st.ShutdownAfterMs)*time.Millisecond)
			res.Stopped = true
		} else {
			o, err = send(s, st.Actor, req)
		}
		if err != nil {
			return res, fmt.Errorf("%s request: %w", s.Name, err)
		}
		// 本侧请求结束后立即恢复场景级规则，避免步骤规则在另一侧执行期间影响本侧的后台调用（如定时探活）。
		s.stub.stepRules(nil)
		s.canon.calls(o.Stub)
		obs[i] = o
	}
	res.Ref, res.Cand = obs[0], obs[1]
	if st.Change != nil {
		return approvedChangeResult(res, st.Change, cand)
	}
	res.Diffs = compareObserved(obs[0], obs[1], st.Normalize, st.StubOrder)
	if len(st.Concurrent) == 0 {
		res.Expect = checkExpect(st.Expect, obs[0])
	}
	if !st.SkipSide {
		rs, err := ref.snapshot()
		if err != nil {
			return res, err
		}
		cs, err := cand.snapshot()
		if err != nil {
			return res, err
		}
		ref.canon.snapshot(rs)
		cand.canon.snapshot(cs)
		res.Diffs = append(res.Diffs, compareSnapshots(rs, cs)...)
	}
	res.Pass = len(res.Diffs) == 0 && len(res.Expect) == 0
	return res, nil
} // 在两侧执行同一步骤并比较

// sendConcurrent 在本侧同时发出一组请求，返回聚合结果（各响应的"状态 正文"排序后逐行拼接）与各响应。
// 聚合使响应比较与完成顺序无关；数据库与 Redis 的最终状态由调用方照常比较。
func sendConcurrent(s *Side, actor string, reqs []Request) (Observed, []Observed, error) {
	each := make([]Observed, len(reqs))
	errs := make([]error, len(reqs))
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i, r := range reqs {
		wg.Add(1)
		go func(i int, r Request) {
			defer wg.Done()
			<-start
			each[i], errs[i] = send(s, actor, r)
		}(i, r) // 等待统一起跑后发送
	}
	close(start)
	wg.Wait()
	lines := make([]string, len(reqs))
	for i, o := range each {
		if errs[i] != nil {
			return Observed{}, nil, errs[i]
		}
		lines[i] = fmt.Sprintf("%d %s", o.Status, o.Body)
	}
	sort.Strings(lines)
	var calls []StubCall
	for _, o := range each {
		calls = append(calls, o.Stub...) // 外部调用归属于哪个并发请求取决于时序，合并后按内容排序
	}
	calls = append(calls, s.stub.takeCalls()...)
	sort.SliceStable(calls, func(i, j int) bool { return fmt.Sprint(calls[i]) < fmt.Sprint(calls[j]) }) // 按调用内容排序
	return Observed{Status: 200, Body: strings.Join(lines, "\n"), Stub: calls}, each, nil
} // 并发发送一组请求

func send(s *Side, actor string, r Request) (Observed, error) {
	url := fmt.Sprintf("http://127.0.0.1:%d%s", s.Port, r.Path)
	if r.Query != "" {
		url += "?" + r.Query
	}
	var body io.Reader
	ctype := r.ContentType
	switch {
	case r.Multipart != nil:
		buf := &bytes.Buffer{}
		mw := multipart.NewWriter(buf)
		_ = mw.SetBoundary("contractharnessboundary")
		for _, k := range sortedKeys(r.Multipart.Fields) {
			_ = mw.WriteField(k, r.Multipart.Fields[k])
		}
		for _, f := range r.Multipart.Files {
			w, err := mw.CreateFormFile(f.Field, f.Filename)
			if err != nil {
				return Observed{}, err
			}
			content := []byte(f.Content)
			if f.Fixture != "" {
				b, err := os.ReadFile(filepath.Join("tests/contract/fixtures/files", f.Fixture))
				if err != nil {
					return Observed{}, err
				}
				content = b
			}
			_, _ = w.Write(content)
		}
		_ = mw.Close()
		body = buf
		if ctype == "" {
			ctype = mw.FormDataContentType()
		}
	case r.Raw != nil:
		body = strings.NewReader(*r.Raw)
	case r.JSON != nil:
		b, err := json.Marshal(normalizeYAML(r.JSON))
		if err != nil {
			return Observed{}, err
		}
		body = bytes.NewReader(b)
		if ctype == "" {
			ctype = "application/json"
		}
	}
	method := r.Method
	if method == "" {
		method = "GET"
	}
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return Observed{}, err
	}
	if ctype != "" {
		req.Header.Set("Content-Type", ctype)
	}
	for k, v := range r.Headers {
		req.Header.Set(k, v)
	}
	resp, err := s.client(actor).Do(req)
	if err != nil {
		return Observed{}, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return Observed{}, err
	}
	o := observe(resp, b)
	// 给异步外部调用留出完成时间后再收集轨迹。
	time.Sleep(30 * time.Millisecond)
	o.Stub = s.stub.takeCalls()
	return o, nil
} // 构造并发送请求，返回观察结果

// runParallel 两侧同时准备、同时等待并并发请求。
func runParallel(st Step, req Request, ref, cand *Side, obs *[2]Observed) error {
	sides := []*Side{ref, cand}
	for _, s := range sides {
		for _, raw := range st.SQL {
			q, err := renderTemplate("step-sql", raw)
			if err != nil {
				return err
			}
			if err := s.execSQL(q); err != nil {
				return fmt.Errorf("%s step sql: %w", s.Name, err)
			}
		}
		s.stub.stepRules(st.Stub)
	}
	if st.SleepMs > 0 {
		time.Sleep(time.Duration(st.SleepMs) * time.Millisecond)
	}
	errs := make([]error, 2)
	done := make(chan struct{}, 2)
	for i, s := range sides {
		go func(i int, s *Side) {
			obs[i], errs[i] = send(s, st.Actor, req)
			done <- struct{}{}
		}(i, s) // 并发发送请求
	}
	<-done
	<-done
	for i, s := range sides {
		if errs[i] != nil {
			return fmt.Errorf("%s request: %w", s.Name, errs[i])
		}
		s.stub.stepRules(nil)
		s.canon.calls(obs[i].Stub)
	}
	return nil
} // 并行执行一个步骤

// sendDuringShutdown 发出请求后在 after 时刻发送 SIGTERM，记录请求结果、退出状态与关停耗时（取整到秒）。
func sendDuringShutdown(s *Side, actor string, r Request, after time.Duration) (Observed, error) {
	type result struct {
		o   Observed
		err error
	}
	ch := make(chan result, 1)
	go func() {
		o, err := send(s, actor, r)
		ch <- result{o, err}
	}() // 异步发送请求
	time.Sleep(after)
	signalled := time.Now()
	exit, _ := s.stop()
	took := time.Since(signalled)
	res := <-ch
	o := res.o
	if res.err != nil {
		// 进程退出导致连接中断：只记录错误类别，不比较本机错误文本。
		o = Observed{Status: -1, Body: "transport-error", Stub: s.stub.takeCalls()}
	}
	o.Shutdown = fmt.Sprintf("%s after ~%ds", exit, int(took.Round(time.Second).Seconds()))
	return o, nil
} // 在进程关停期间发送请求

// approvedChangeResult 按经批准的变更判定步骤：旧版须符合 legacy 断言，候选须符合 candidate 断言与候选库查询。
func approvedChangeResult(res StepResult, c *ApprovedChange, cand *Side) (StepResult, error) {
	res.Change = c.ID
	for _, e := range checkExpect(c.Legacy, res.Ref) {
		res.Expect = append(res.Expect, c.ID+" legacy: "+e)
	}
	for _, e := range checkExpect(c.Candidate, res.Cand) {
		res.Expect = append(res.Expect, c.ID+" candidate: "+strings.Replace(e, "ref got", "cand got", 1))
	}
	for _, q := range c.CandidateSQL {
		got, err := cand.queryText(q.Query)
		if err != nil {
			return res, fmt.Errorf("%s candidateSQL: %w", c.ID, err)
		}
		if got != q.Want {
			res.Expect = append(res.Expect, fmt.Sprintf("%s candidateSQL %q: want %q, got %q", c.ID, q.Query, q.Want, got))
		}
	}
	res.Pass = len(res.Expect) == 0
	return res, nil
} // 判定经批准的变更步骤

// approvedSchema 是经批准只在候选侧存在的索引（键为"表#index:索引名"）。
var approvedSchema = map[string]bool{}

// schemaDiffs 比较两侧业务表结构：清单中的索引允许（且必须）只在候选侧存在，其余任何差异都要报告。
func schemaDiffs(ref, cand map[string]string) []string {
	var out []string
	for _, k := range unionKeys(ref, cand) {
		if approvedSchema[k] && ref[k] == "" && cand[k] != "" {
			continue
		}
		if ref[k] != cand[k] {
			out = append(out, fmt.Sprintf("%s: ref %q cand %q", k, ref[k], cand[k]))
		}
	}
	for _, k := range sortedKeys(approvedSchema) {
		if ref[k] != "" || cand[k] == "" {
			out = append(out, fmt.Sprintf("%s: approved index expected only on the candidate: ref %q cand %q", k, ref[k], cand[k]))
		}
	}
	return out
} // 比较表结构并套用批准清单

// loadApproved 读入批准清单；每行须有 id、批准依据（决策编号）与说明。
func loadApproved(path string, into map[string]bool) error {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	rows, err := csv.NewReader(bytes.NewReader(b)).ReadAll()
	if err != nil {
		return err
	}
	for i, r := range rows {
		if i == 0 {
			continue
		}
		if len(r) != 3 || strings.TrimSpace(r[0]) == "" || strings.TrimSpace(r[1]) == "" || strings.TrimSpace(r[2]) == "" {
			return fmt.Errorf("%s line %d: need id,decision,summary", path, i+1)
		}
		into[r[0]] = true
	}
	return nil
} // 读入经批准的变更清单

func checkExpect(e *Expect, o Observed) []string {
	if e == nil {
		return nil
	}
	var out []string
	if e.Status != nil && *e.Status != o.Status {
		out = append(out, fmt.Sprintf("expect status %d, ref got %d", *e.Status, o.Status))
	}
	if e.Contains != nil && !strings.Contains(o.Body, *e.Contains) {
		out = append(out, fmt.Sprintf("expect body containing %q, ref got %q", *e.Contains, trunc(o.Body)))
	}
	if e.Code != nil || e.Msg != nil {
		var env struct {
			Code *json.Number `json:"code"`
			Msg  *string      `json:"msg"`
		}
		if err := json.Unmarshal([]byte(o.Body), &env); err != nil {
			return append(out, fmt.Sprintf("expect JSON envelope, ref body %q", trunc(o.Body)))
		}
		if e.Code != nil && (env.Code == nil || env.Code.String() != fmt.Sprint(*e.Code)) {
			out = append(out, fmt.Sprintf("expect code %d, ref got %v", *e.Code, env.Code))
		}
		if e.Msg != nil && (env.Msg == nil || *env.Msg != *e.Msg) {
			out = append(out, fmt.Sprintf("expect msg %q, ref got %v", *e.Msg, env.Msg))
		}
	}
	return out
} // 校验参考侧是否到达场景声明的分支

func compareCalls(a, b []StubCall) string {
	if fmt.Sprint(a) != fmt.Sprint(b) {
		return fmt.Sprintf("ref %+v cand %+v", a, b)
	}
	return ""
} // 比较两组外部调用

func renderFixture(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return renderTemplate(filepath.Base(path), string(b))
} // 渲染夹具 SQL 文件

func renderTemplate(name, text string) (string, error) {
	t, err := template.New(name).Funcs(template.FuncMap{
		"sha256": sha256Hex,
		"aes":    func(plain, salt string) string { return aesEncrypt(plain+salt, fixtureEncryptKey) }, // 生成旧版加盐密文
		"key":    func() string { return fixtureEncryptKey },                                           // 返回夹具密钥
	}).Parse(text)
	if err != nil {
		return "", err
	}
	buf := &bytes.Buffer{}
	if err := t.Execute(buf, nil); err != nil {
		return "", err
	}
	return buf.String(), nil
} // 渲染夹具 SQL 模板

// aesEncrypt 按旧版 utils.AesEncrypt 的格式（AES-CBC、IV=密钥前 16 字节、PKCS7、RawURL Base64）生成夹具密文。
func aesEncrypt(orig, key string) string {
	k := []byte(key)
	block, err := aes.NewCipher(k)
	if err != nil {
		panic(err)
	}
	bs := block.BlockSize()
	data := []byte(orig)
	pad := bs - len(data)%bs
	data = append(data, bytes.Repeat([]byte{byte(pad)}, pad)...)
	out := make([]byte, len(data))
	cipher.NewCBCEncrypter(block, k[:bs]).CryptBlocks(out, data)
	return base64.RawURLEncoding.EncodeToString(out)
} // 生成夹具加密字段

func writeReport(dir string, rep *Report) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "report.json"), b, 0o644)
} // 写出 JSON 报告

func mustAbs(p string) string {
	a, err := filepath.Abs(p)
	if err != nil {
		panic(err)
	}
	return a
} // 转绝对路径
