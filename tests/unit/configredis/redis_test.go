// 本测试包目录内的 conf/config.yaml 是测试夹具：config/config 在 init() 中读取工作目录下的 conf/config.yaml。
package configredis

import (
	"net"
	"testing"

	"wejh-go/config/config"
)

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
