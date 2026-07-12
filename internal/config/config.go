package config

import (
	"os"

	"github.com/kelseyhightower/envconfig"
	"github.com/subosito/gotenv"
)

type Config struct {
	DB         DBConfig
	HostDomain string `envconfig:"HOST_DOMAIN" default:"http://localhost:8080"`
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
