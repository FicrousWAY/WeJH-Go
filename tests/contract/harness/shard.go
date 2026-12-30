package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
)

// scenarioCost 估算一个场景的耗时（步数为主，重启两侧进程约等于十几步），用于把场景均匀分到各份。
func scenarioCost(sc Scenario) int {
	cost := 2
	for _, st := range sc.Steps {
		cost += max(1, st.Repeat) + st.SleepMs/50
		if st.ShutdownAfterMs > 0 {
			cost += 100
		}
		for _, r := range st.Stub {
			cost += r.DelayMs / 50 // 模拟超时的外部响应
		}
	}
	if sc.Restart {
		cost += 15
	}
	return cost
} // 估算场景耗时

// shardScenarios 返回应运行的场景 id：先按 filter 过滤，分片时再用"最长优先放入最空的一份"分配（结果确定）。
func shardScenarios(suites []*Suite, filter *regexp.Regexp, shard, shards int) map[string]bool {
	var all []Scenario
	for _, su := range suites {
		for _, sc := range su.Scenarios {
			if filter == nil || filter.MatchString(sc.ID) {
				all = append(all, sc)
			}
		}
	}
	out := map[string]bool{}
	if shards <= 1 {
		for _, sc := range all {
			out[sc.ID] = true
		}
		return out
	}
	sort.SliceStable(all, func(i, j int) bool { return scenarioCost(all[i]) > scenarioCost(all[j]) }) // 按耗时降序
	load := make([]int, shards)
	for _, sc := range all {
		best := 0
		for i := range load {
			if load[i] < load[best] {
				best = i
			}
		}
		load[best] += scenarioCost(sc)
		if best == shard {
			out[sc.ID] = true
		}
	}
	return out
} // 选出本份场景

// runShards 用同一可执行文件并行启动 n 个子进程（各用一个实例与一份场景），合并报告并给出与单进程相同的摘要与退出码。
func runShards(n int, out, contracts string, full bool) int {
	args := make([]string, 0, len(os.Args))
	for i := 1; i < len(os.Args); i++ {
		a := strings.TrimLeft(os.Args[i], "-")
		if a == "out" || a == "shards" {
			i++ // 跳过取值，下面为每份重新指定
			continue
		}
		if strings.HasPrefix(a, "out=") || strings.HasPrefix(a, "shards=") || a == "require-full-coverage" {
			continue
		}
		args = append(args, os.Args[i])
	}
	outputs := make([][]byte, n)
	codes := make([]int, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			dir := filepath.Join(out, fmt.Sprintf("shard%d", i))
			cmd := exec.Command(os.Args[0], append(append([]string{}, args...), "-out", dir, "-instance", fmt.Sprint(i), "-shard", fmt.Sprintf("%d/%d", i, n))...)
			outputs[i], _ = cmd.CombinedOutput()
			codes[i] = cmd.ProcessState.ExitCode()
		}() // 运行一份场景
	}
	wg.Wait()

	merged := &Report{CoverageEnforce: full}
	covered, unknown := map[string]bool{}, map[string]bool{}
	fatal := false
	for i := 0; i < n; i++ {
		for _, line := range strings.Split(string(outputs[i]), "\n") {
			if line != "" && !strings.HasPrefix(line, "scenarios=") {
				fmt.Println(line) // 失败明细原样输出；各份自己的摘要行由合并后的摘要代替
			}
		}
		var one Report
		path := filepath.Join(out, fmt.Sprintf("shard%d", i), "report.json")
		b, err := os.ReadFile(path)
		if err == nil {
			err = json.Unmarshal(b, &one)
		}
		if err != nil || one.FatalError != "" {
			fmt.Printf("SHARD %d FATAL (exit %d): %v %s\n", i, codes[i], err, one.FatalError)
			fatal = true
			continue
		}
		if merged.StartedAt == "" {
			merged.StartedAt, merged.RefBin, merged.CandBin = one.StartedAt, one.RefBin, one.CandBin
			merged.SessionDriver, merged.ProbeDuration = one.SessionDriver, one.ProbeDuration
		}
		merged.Scenarios += one.Scenarios
		merged.Steps += one.Steps
		merged.Failed += one.Failed
		merged.PassedSteps += one.PassedSteps
		merged.ChangeSteps += one.ChangeSteps
		merged.Lifecycle = append(merged.Lifecycle, one.Lifecycle...)
		merged.EnvInvalid = append(merged.EnvInvalid, one.EnvInvalid...)
		merged.Results = append(merged.Results, one.Results...)
		for _, r := range one.Covered {
			covered[r] = true
		}
		for _, r := range one.UnknownRoutes {
			unknown[r] = true
		}
	}
	var routes []struct{ Method, Path string }
	b, err := os.ReadFile(contracts)
	if err == nil {
		err = json.Unmarshal(b, &routes)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "FATAL:", err)
		return 1
	}
	for _, r := range routes {
		k := r.Method + " " + r.Path
		if covered[k] {
			merged.Covered = append(merged.Covered, k)
		} else {
			merged.Uncovered = append(merged.Uncovered, k)
		}
	}
	merged.UnknownRoutes = sortedKeys(unknown)
	if err := writeReport(out, merged); err != nil {
		fmt.Fprintln(os.Stderr, "write report:", err)
		return 1
	}
	fmt.Printf("scenarios=%d steps=%d failed=%d lifecycleDiffs=%d covered=%d/%d unknownRouteRefs=%d approvedChangeSteps=%d\n",
		merged.Scenarios, merged.Steps, merged.Failed, len(merged.Lifecycle), len(merged.Covered), len(routes), len(merged.UnknownRoutes), merged.ChangeSteps)
	switch {
	case fatal:
		return 1
	case len(merged.EnvInvalid) > 0:
		return 3
	case merged.Failed > 0 || len(merged.Lifecycle) > 0 || len(merged.UnknownRoutes) > 0 || (full && len(merged.Uncovered) > 0):
		return 1
	}
	return 0
} // 并行运行全部分片并合并报告
