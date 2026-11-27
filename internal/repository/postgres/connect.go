package postgres

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"time"

	"github.com/gmalka/walletTest/internal/config"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func NewPostgresConnection(
	ctx context.Context,
	cfg config.DbConfig,
) (*sqlx.DB, error) {
	dsn := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.User, cfg.Password),
		Host:   net.JoinHostPort(cfg.Host, cfg.Port),
		Path:   "/" + cfg.DBName,
	}

	query := dsn.Query()
	query.Set("sslmode", cfg.SSLMode)
	query.Set("connect_timeout", cfg.ConnectTimeoutSeconds)
	dsn.RawQuery = query.Encode()

	db, err := sqlx.ConnectContext(ctx, "postgres", dsn.String())
	if err != nil {
		if db != nil {
			db.Close()
		}
		return nil, fmt.Errorf("connect to postgres: %w", err)
	}

	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(60 * time.Minute)

	return db, nil
}
