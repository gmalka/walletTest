package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gmalka/walletTest/internal/config"
	"github.com/gmalka/walletTest/internal/repository/postgres"
	"github.com/gmalka/walletTest/internal/service/wallet"
	walletHTTP "github.com/gmalka/walletTest/internal/transport/http"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	logger := zerolog.New(os.Stderr).With().Timestamp().Logger()
	logLevel := zerolog.InfoLevel
	if value := os.Getenv("LOG_LEVEL"); value != "" {
		level, err := zerolog.ParseLevel(value)
		if err != nil {
			logger.Fatal().Err(err).Msg("Invalid LOG_LEVEL")
		}
		logLevel = level
	}
	log.Logger = logger.Level(logLevel)

	if err := run(); err != nil {
		log.Fatal().Err(err).Msg("Wallet application stopped")
	}
}

func run() error {
	dbConfig, err := config.Postgres()
	if err != nil {
		return err
	}

	httpConfig, err := config.HTTP()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := postgres.NewPostgresConnection(ctx, dbConfig)
	if err != nil {
		return err
	}
	defer db.Close()

	repository := postgres.NewWalletRepository(db)
	service := wallet.NewWalletStorage(repository)
	handler := walletHTTP.NewWalletHandler(service)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", httpConfig.Port),
		Handler:           mux,
		ReadHeaderTimeout: httpConfig.ReadHeaderTimeout,
		ReadTimeout:       httpConfig.ReadTimeout,
		WriteTimeout:      httpConfig.WriteTimeout,
		IdleTimeout:       httpConfig.IdleTimeout,
	}

	go func() {
		log.Info().Str("addr", server.Addr).Msg("Starting HTTP server")
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Err(err).Msg("HTTP server failed")
			stop()
		}
	}()

	<-ctx.Done()

	log.Info().Msg("Shutting down HTTP server")
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShutdown()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return err
	}
	return nil
}
