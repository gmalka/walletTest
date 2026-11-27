package config

import (
	"fmt"
	"strconv"

	"github.com/kelseyhightower/envconfig"
)

type DbConfig struct {
	Host                  string `envconfig:"DB_HOST" required:"true"`
	Port                  string `envconfig:"DB_PORT" default:"5432"`
	User                  string `envconfig:"DB_USERNAME" required:"true"`
	DBName                string `envconfig:"DB_NAME" required:"true"`
	Password              string `envconfig:"DB_PASSWORD" required:"true"`
	SSLMode               string `envconfig:"DB_SSLMODE" default:"require"`
	ConnectTimeoutSeconds string `envconfig:"DB_CONNECT_TIMEOUT" default:"5"`
}

func Postgres() (DbConfig, error) {
	var cfg DbConfig
	if err := envconfig.Process("", &cfg); err != nil {
		return DbConfig{}, fmt.Errorf("load PostgreSQL config: %w", err)
	}
	if seconds, err := strconv.Atoi(cfg.ConnectTimeoutSeconds); err != nil || seconds <= 0 {
		return DbConfig{}, fmt.Errorf("DB_CONNECT_TIMEOUT must be a positive integer in seconds")
	}
	return cfg, nil
}
