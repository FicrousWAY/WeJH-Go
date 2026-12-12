package main

import (
	"strings"
	"testing"
	"time"
)

// TestStallProblem 覆盖 H-1：单调时钟不前进而墙钟前进（macOS 休眠）必须判为环境无效，正常与卡顿情况保持原判定。
func TestStallProblem(t *testing.T) {
	cases := []struct {
		name       string
		mono, wall time.Duration
		want       string
	}{
		{"normal", 300 * time.Millisecond, 301 * time.Millisecond, ""},
		{"sleep during the step (D-040: 12 min)", 2 * time.Second, 12*time.Minute + 2*time.Second, "host sleep"},
		{"wall clock set back", 5 * time.Second, time.Second, "clock jump"},
		{"stall without sleep", 25 * time.Second, 25 * time.Second, "took 25s"},
		{"small NTP slew", time.Second, 2500 * time.Millisecond, ""},
	}
	for _, c := range cases {
		got := stallProblem(c.mono, c.wall, 20*time.Second)
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: stallProblem(%s, %s) = %q, want containing %q", c.name, c.mono, c.wall, got, c.want)
		}
	}
} // 校验宿主休眠与卡顿判定

// TestElapsedWallUsesWallClock 确认 elapsed 的墙钟耗时不受单调读数影响（Round(0) 去掉单调读数）。
func TestElapsedWallUsesWallClock(t *testing.T) {
	began := time.Now().Add(-time.Second)
	mono, wall := elapsed(began)
	if mono < time.Second || wall < time.Second-10*time.Millisecond {
		t.Fatalf("elapsed = %s, %s", mono, wall)
	}
} // 校验耗时计算
