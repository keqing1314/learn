package config

import (
	"flag"
	"fmt"
	"log"
	"sync"

	"github.com/spf13/viper"
)

type Config struct {
	Database DatabaseConf `mapstructure:"database"`
	Server   ServerConf   `mapstructure:"server"`
}

type DatabaseConf struct {
	DSN string `mapstructure:"dsn"`
}

type ServerConf struct {
	Addr string `mapstructure:"addr"`
}

var (
	globalConf *Config
	once       sync.Once
	err        error
)

func initConf() (*Config, error) {
	configPath := flag.String("config", "", "配置文件路径")
	flag.Parse()

	v := viper.New()

	if *configPath == "" {
		// 默认配置读取config.yaml
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath("configs")
		v.AddConfigPath("../../configs")
	} else {
		// -config 指定使用的配置文件
		v.SetConfigFile(*configPath)
	}

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("readInConfig:%w", err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal:%w", err)
	}
	return &cfg, nil
}

func Load() *Config {
	once.Do(func() {
		if globalConf == nil {
			globalConf, err = initConf()
			if err != nil {
				log.Fatalf("配置加载失败：%v", err.Error())
			}
		}
	})
	return globalConf
}
