package main

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/yayifications/playable/apps/api/internal/config"
	"github.com/yayifications/playable/apps/api/internal/database"
	"github.com/yayifications/playable/apps/api/internal/game"
	"github.com/yayifications/playable/apps/api/internal/httpapi"
	"github.com/yayifications/playable/database/migrations"
	"github.com/yayifications/playable/database/seeds"
)

func main() {
	if err := run(); err != nil {
		slog.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	appConfig, err := config.Load()
	if err != nil {
		return err
	}

	if err := migrate(appConfig.DatabaseURL); err != nil {
		return fmt.Errorf("migrate database: %w", err)
	}

	pool, err := pgxpool.New(context.Background(), appConfig.DatabaseURL)
	if err != nil {
		return fmt.Errorf("create database pool: %w", err)
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		return fmt.Errorf("ping database: %w", err)
	}

	if appConfig.Environment == "development" && appConfig.SeedDevelopmentData {
		if err := seedDevelopmentData(context.Background(), pool); err != nil {
			return fmt.Errorf("seed development data: %w", err)
		}
	}

	queries := database.New(pool)
	gameService := game.NewService(queries, game.Config{
		TagApprovalThreshold: appConfig.TagApprovalThreshold,
		TagReportThreshold:   appConfig.TagReportThreshold,
	})
	router := httpapi.NewRouter(gameService, httpapi.RouterConfig{
		Environment:         appConfig.Environment,
		WebOrigin:           appConfig.WebOrigin,
		IdentitySecret:      appConfig.IdentitySecret,
		InternalProxySecret: appConfig.InternalProxySecret,
		IdentityStore:       queries,
		VoteRateLimit:       appConfig.VoteRateLimit,
		TagRateLimit:        appConfig.TagRateLimit,
	})

	server := &http.Server{
		Addr:              ":" + appConfig.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	serverErrors := make(chan error, 1)
	go func() {
		slog.Info("api listening", "port", appConfig.Port, "environment", appConfig.Environment)
		serverErrors <- server.ListenAndServe()
	}()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		if err != nil && err != http.ErrServerClosed {
			return err
		}
	case <-signals:
		shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdownContext)
	}

	return nil
}

func migrate(databaseURL string) error {
	databaseConnection, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return err
	}
	defer databaseConnection.Close()

	goose.SetBaseFS(migrations.Files)
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	return goose.Up(databaseConnection, ".")
}

func seedDevelopmentData(ctx context.Context, pool *pgxpool.Pool) error {
	seedSQL, err := fs.ReadFile(seeds.Files, "development.sql")
	if err != nil {
		return err
	}
	_, err = pool.Exec(ctx, string(seedSQL))
	return err
}
