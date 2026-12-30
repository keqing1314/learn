package config

import (
	"flag"
	"fmt"
	"log"
	"sync"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConf  `mapstructure:"server"`
	Database DatabseConf `mapstructure:"database"`
}

type DatabseConf struct {
	Driver string `mapstructure:"driver"`
	DSN    string `mapstructure:"dsn"`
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
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath("configs")
		v.AddConfigPath("../../configs")
	} else {
		v.SetConfigFile(*configPath)
	}

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("ReadInConfig:%w", err)
	}

	var conf Config
	if err := v.Unmarshal(&conf); err != nil {
		return nil, fmt.Errorf("Unmarshal:%w", err)
	}
	return &conf, nil
}

func Load() *Config {
	once.Do(func() {
		if globalConf == nil {
			globalConf, err = initConf()
			if err != nil {
				log.Fatalf("配置文件加载失败:%v", err)
			}
		}
	})
	return globalConf
}
