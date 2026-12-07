package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yayifications/playable/apps/api/internal/catalogimport"
	"github.com/yayifications/playable/apps/api/internal/dbmigrate"
	"github.com/yayifications/playable/apps/api/internal/igdb"
)

type workerConfig struct {
	lookbackDays int
	limit        int
	hourUTC      int
	once         bool
	force        bool
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	defaults, err := loadWorkerDefaults()
	if err != nil {
		return err
	}
	config := defaults
	flag.IntVar(&config.lookbackDays, "lookback-days", defaults.lookbackDays, "release window checked on each run (1-365 days)")
	flag.IntVar(&config.limit, "limit", defaults.limit, "maximum IGDB candidates checked per run (1-5000)")
	flag.IntVar(&config.hourUTC, "hour-utc", defaults.hourUTC, "daily execution hour in UTC (0-23)")
	flag.BoolVar(&config.once, "once", false, "run at most one due synchronization and exit")
	flag.BoolVar(&config.force, "force", false, "run even when a synchronization already completed today")
	flag.Parse()
	if err := validateWorkerConfig(config); err != nil {
		return err
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	if err := dbmigrate.Up(databaseURL); err != nil {
		return fmt.Errorf("migrate database: %w", err)
	}
	client, err := igdb.New(os.Getenv("IGDB_CLIENT_ID"), os.Getenv("IGDB_CLIENT_SECRET"))
	if err != nil {
		return err
	}
	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer pool.Close()
	if err := pool.Ping(context.Background()); err != nil {
		return fmt.Errorf("ping database: %w", err)
	}

	workerContext, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	importer := catalogimport.New(pool, client)
	runSync := func(force bool) error {
		now := time.Now().UTC()
		if !force {
			due, err := importer.RecentSyncDue(workerContext, now)
			if err != nil {
				return err
			}
			if !due {
				log.Printf("recent catalog synchronization already completed or running for %s UTC", now.Format(time.DateOnly))
				return nil
			}
		}
		runContext, cancel := context.WithTimeout(workerContext, 20*time.Minute)
		defer cancel()
		result, err := importer.SyncRecent(runContext, now, config.lookbackDays, config.limit)
		if err != nil {
			return fmt.Errorf("recent catalog synchronization failed (job %s): %w", result.JobID, err)
		}
		log.Printf("recent catalog synchronization completed: job=%s inserted_drafts=%d updated_drafts=%d skipped=%d requests=%d",
			result.JobID, result.Imported, result.Updated, result.Skipped, len(result.Requests))
		return nil
	}

	if config.once {
		return runSync(config.force)
	}
	force := config.force
	for {
		if err := runSync(force); err != nil {
			log.Printf("synchronization error; retrying in one hour: %v", err)
			force = false
			if !wait(workerContext, time.Hour) {
				return nil
			}
			continue
		}
		force = false
		next := nextDailyRun(time.Now().UTC(), config.hourUTC)
		log.Printf("next recent catalog synchronization scheduled for %s", next.Format(time.RFC3339))
		if !wait(workerContext, time.Until(next)) {
			return nil
		}
	}
}

func loadWorkerDefaults() (workerConfig, error) {
	lookback, err := environmentInt("CATALOG_SYNC_LOOKBACK_DAYS", 30)
	if err != nil {
		return workerConfig{}, err
	}
	limit, err := environmentInt("CATALOG_SYNC_LIMIT", 1000)
	if err != nil {
		return workerConfig{}, err
	}
	hour, err := environmentInt("CATALOG_SYNC_HOUR_UTC", 4)
	if err != nil {
		return workerConfig{}, err
	}
	config := workerConfig{lookbackDays: lookback, limit: limit, hourUTC: hour}
	return config, validateWorkerConfig(config)
}

func environmentInt(name string, fallback int) (int, error) {
	value := os.Getenv(name)
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer", name)
	}
	return parsed, nil
}

func validateWorkerConfig(config workerConfig) error {
	if config.lookbackDays < 1 || config.lookbackDays > 365 {
		return fmt.Errorf("lookback days must be between 1 and 365")
	}
	if config.limit < 1 || config.limit > 5000 {
		return fmt.Errorf("limit must be between 1 and 5000")
	}
	if config.hourUTC < 0 || config.hourUTC > 23 {
		return fmt.Errorf("UTC hour must be between 0 and 23")
	}
	return nil
}

func nextDailyRun(now time.Time, hourUTC int) time.Time {
	now = now.UTC()
	next := time.Date(now.Year(), now.Month(), now.Day(), hourUTC, 0, 0, 0, time.UTC)
	if !next.After(now) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}

func wait(ctx context.Context, duration time.Duration) bool {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
