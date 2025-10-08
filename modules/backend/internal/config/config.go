package config

import (
	"github.com/caarlos0/env/v11"
	"github.com/dxh9845/workers-containers/backend/pkg/workers"
)

type (
	Config struct {
		Http    httpConfig
		Workers workers.Environment
	}

	httpConfig struct {
		Addr string `env:"HTTP_ADDR" envDefault:":8080"`
	}
)

func ParseConfig(cfg *Config) error {
	return env.Parse(cfg)
}
