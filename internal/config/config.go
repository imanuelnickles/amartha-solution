package config

import (
	"os"

	"github.com/kelseyhightower/envconfig"
	"github.com/subosito/gotenv"
)

type Config struct {
	DB DBConfig
}

func Load() (Config, error) {
	var cfg Config

	if _, err := os.Stat(".env"); err == nil {
		if err := gotenv.Load(); err != nil {
			return Config{}, err
		}
	}

	err := envconfig.Process("", &cfg)
	return cfg, err
}
