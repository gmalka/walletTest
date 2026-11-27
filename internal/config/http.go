package config

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type HTTPConfig struct {
	Port              uint16        `envconfig:"HTTP_PORT" default:"8080"`
	ReadHeaderTimeout time.Duration `envconfig:"HTTP_READ_HEADER_TIMEOUT" default:"5s"`
	ReadTimeout       time.Duration `envconfig:"HTTP_READ_TIMEOUT" default:"10s"`
	WriteTimeout      time.Duration `envconfig:"HTTP_WRITE_TIMEOUT" default:"10s"`
	IdleTimeout       time.Duration `envconfig:"HTTP_IDLE_TIMEOUT" default:"60s"`
}

func HTTP() (HTTPConfig, error) {
	var cfg HTTPConfig
	if err := envconfig.Process("", &cfg); err != nil {
		return HTTPConfig{}, fmt.Errorf("load HTTP config: %w", err)
	}
	return cfg, nil
}
