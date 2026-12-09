// 本测试包目录内的 conf/config.yaml 是测试夹具：TestMain 通过 config.Boot 读取工作目录下的 conf/config.yaml。
package configredis

import (
	"net"
	"os"
	"testing"

	"wejh-go/config/config"
)

// TestMain 在运行测试前加载配置（应用由 kernel 引导，测试不经过 kernel，需要显式加载）。
func TestMain(m *testing.M) {
	config.Boot()
	os.Exit(m.Run())
} // 加载配置后运行测试

func TestRedisEndpointJoin(t *testing.T) {
	cases := []struct {
		addrs []string
		want  string
	}{
		{[]string{"[fd00::10]:6379"}, "[fd00::10]:6379"},
		{[]string{"10.0.0.5:6380"}, "10.0.0.5:6380"},
		{[]string{"redis"}, "redis:6379"},
		{nil, "localhost:6379"},
	}
	for _, c := range cases {
		config.Config.Set("redis.addrs", c.addrs)
		host, port, _, _ := config.RedisEndpoint()
		if got := net.JoinHostPort(host, port); got != c.want {
			t.Fatalf("addrs %v: got %q, want %q", c.addrs, got, c.want)
		}
	}
} // 校验 redis.addrs 解析后重新拼接的地址
