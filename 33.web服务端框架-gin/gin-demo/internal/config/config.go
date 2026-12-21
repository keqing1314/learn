package config

import "sync"

type Config struct {
	Addr string
}

var (
	once   sync.Once
	config *Config
)

func Load() *Config {
	once.Do(func() {
		if config == nil {
			// 这里是模拟配置
			// 实际开发我使用viper
			config = &Config{
				Addr: ":8081",
			}
		}
	})

	return config
}
