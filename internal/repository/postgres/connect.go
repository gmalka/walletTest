package postgres

import (
    "context"
    "fmt"
    "net"
    "net/url"
    "time"

    "github.com/jmoiron/sqlx"
    _ "github.com/lib/pq"
)

type DbConfig struct {
    Host     string
    Port     string
    User     string
    Dbname   string
    Password string
    Sslmode  string
}

func NewPostgresConnection(
    ctx context.Context,
    config DbConfig,
) (*sqlx.DB, error) {
    dsn := url.URL{
        Scheme: "postgres",
        User:   url.UserPassword(config.User, config.Password),
        Host:   net.JoinHostPort(config.Host, config.Port),
        Path:   "/" + config.Dbname,
    }

    query := dsn.Query()
    query.Set("sslmode", config.Sslmode)
    dsn.RawQuery = query.Encode()

    db, err := sqlx.ConnectContext(ctx, "postgres", dsn.String())
    if err != nil {
        return nil, fmt.Errorf("connect to postgres: %w", err)
    }

    db.SetMaxOpenConns(20)
    db.SetMaxIdleConns(10)
    db.SetConnMaxLifetime(60 * time.Minute)

    return db, nil
}