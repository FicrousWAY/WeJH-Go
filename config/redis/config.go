package redis

import "wejh-go/config/config"

func getConfig() redisConfig {
	Info := redisConfig{}
	Info.Host, Info.Port, Info.DB, Info.Password = config.RedisEndpoint()
	return Info
} // 读取 mygo 格式的 Redis 配置
