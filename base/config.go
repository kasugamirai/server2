package base

import (
	"sync"

	"github.com/joeshaw/envdecode"
	"github.com/rs/zerolog/log"
)

type (
	// env decode要求field必须 public，而go中public field无法只读
	AppConfig struct {
		config *Config
	}

	Config struct {
		AppMode string `env:"APP_MODE,default=dev"`
		Verbose bool   `env:"VERBOSE,default=false"`
		// DbURL      string `env:"DB_URL,default=postgresql://postgres:postgres@127.0.0.1:5432/postgres?search_path=public&connect_timeout=3"`
		DbURL      string `env:"DB_URL,default=postgresql://postgres:postgres@127.0.0.1:5432/postgres?search_path=dev2&connect_timeout=3"`
		NatsURL    string `env:"NATS_URL,default=nats://127.0.0.1:4222"`
		ListenAddr string `env:"PORT,default=0.0.0.0:8192"`
	}
)

var (
	neverAgain sync.Once
	appConfig  *AppConfig = &AppConfig{}
)

func (c *AppConfig) Config() *Config {
	return c.config
}
func (c *AppConfig) IsDevEnv() bool {
	return c.config.AppMode == "dev"
}

func GlobalConfig() *AppConfig {
	neverAgain.Do(func() {
		config := &Config{}
		err := envdecode.Decode(config)
		if err != nil {
			log.Fatal().Err(err).Msg("load config failed")
		}
		appConfig.config = config

		// dev模式使用从环境变量中读取的值
		// 其他模式就使用预定义的服务器URL了
		if config.AppMode == "dev" {
		} else if config.AppMode == "local" {
		} else if config.AppMode == "stg" {
		} else if config.AppMode == "prod" {
		} else {
			log.Fatal().Msg("unknown app mode")
		}

		log.Info().
			Str("app mode", config.AppMode).
			Msg("config load ok")

	})
	return appConfig
}
