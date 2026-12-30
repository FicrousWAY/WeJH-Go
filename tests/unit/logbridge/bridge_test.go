// 本测试包目录内的 conf/config.yaml 是测试夹具：TestMain 读取工作目录下的 conf/config.yaml，
// nlog 通过它取得应用名。
package logbridge

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"wejh-go/config/logger"

	"github.com/sirupsen/logrus"
	"github.com/zjutjh/mygo/config"
	"github.com/zjutjh/mygo/nlog"
	"go.uber.org/zap"
)

// TestMain 在运行测试前加载配置（应用由 kernel 引导，测试不经过 kernel，需要显式加载）。
func TestMain(m *testing.M) {
	if err := config.Boot("conf/"); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
} // 加载配置后运行测试

func readLines(t *testing.T, path string) []map[string]any {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []map[string]any
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		m := map[string]any{}
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			t.Fatalf("not JSON: %s", sc.Text())
		}
		out = append(out, m)
	}
	return out
} // 读取 nlog 输出的 JSON 行

func TestZapToNlogBridge(t *testing.T) {
	file := filepath.Join(t.TempDir(), "app.log")
	conf := nlog.DefaultConfig
	conf.Filename = file
	conf.Level = logrus.InfoLevel
	l := logger.NewZapBridge(nlog.New(conf))

	l.Debug("filtered")
	l.With(zap.String("module", "test")).Error("boom", zap.Error(errors.New("db down")), zap.String("path", "/api/x"), zap.Int("error_code", 200500))
	l.Warn("careful")
	func() {
		defer func() { _ = recover() }() // 吞掉 zap 在 Panic 后触发的 panic
		l.Panic("fatal-ish")
	}() // 记录一条 Panic 级别日志

	lines := readLines(t, file)
	if len(lines) != 3 {
		t.Fatalf("want 3 lines (debug filtered), got %d: %v", len(lines), lines)
	}
	e := lines[0]
	want := map[string]any{"level": "error", "msg": "boom", "error": "db down", "app": "wejh"}
	for k, v := range want {
		if e[k] != v {
			t.Fatalf("field %s = %v, want %v (line %v)", k, e[k], v, e)
		}
	}
	body, _ := e["body"].(map[string]any)
	if body == nil || body["path"] != "/api/x" || body["module"] != "test" || body["error_code"] != float64(200500) {
		t.Fatalf("business fields not carried: %v", e)
	}
	if lines[1]["level"] != "warning" || lines[1]["msg"] != "careful" {
		t.Fatalf("warn line wrong: %v", lines[1])
	}
	pb, _ := lines[2]["body"].(map[string]any)
	if lines[2]["level"] != "panic" || pb == nil || pb["zap_level"] != "panic" {
		t.Fatalf("panic line wrong: %v", lines[2])
	}
} // 校验 zap 日志经桥接写为 nlog JSON 格式

func TestPanicNotDroppedAtLowLevel(t *testing.T) {
	file := filepath.Join(t.TempDir(), "app.log")
	conf := nlog.DefaultConfig
	conf.Filename = file
	conf.Level = logrus.FatalLevel // 低于 error：error/warn/info 都被过滤
	l := logger.NewZapBridge(nlog.New(conf))
	l.Error("filtered")
	l.DPanic("dpanic kept") // 生产模式下 DPanic 不 panic
	func() {
		defer func() { _ = recover() }() // 吞掉 zap 在 Panic 后触发的 panic
		l.Panic("panic kept")
	}() // 记录一条 Panic 级别日志
	lines := readLines(t, file)
	if len(lines) != 2 || lines[0]["msg"] != "dpanic kept" || lines[1]["msg"] != "panic kept" {
		t.Fatalf("want dpanic and panic lines only, got %v", lines)
	}
} // 校验低日志级别下 Panic/DPanic 仍被记录
