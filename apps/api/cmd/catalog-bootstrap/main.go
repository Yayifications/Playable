package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yayifications/playable/apps/api/internal/catalogimport"
	"github.com/yayifications/playable/apps/api/internal/dbmigrate"
	"github.com/yayifications/playable/apps/api/internal/igdb"
)

func main() {
	target := flag.Int("target", 5000, "target number of published IGDB games in the local catalog (1-50000)")
	publish := flag.Bool("publish", false, "publish imported games so they appear in public search")
	flag.Parse()
	if *target < 1 || *target > 50000 {
		log.Fatal("target must be between 1 and 50000")
	}
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	if err := dbmigrate.Up(databaseURL); err != nil {
		log.Fatalf("migrate database: %v", err)
	}
	client, err := igdb.New(os.Getenv("IGDB_CLIENT_ID"), os.Getenv("IGDB_CLIENT_SECRET"))
	if err != nil {
		log.Fatal(err)
	}
	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Minute)
	defer cancel()
	result, err := catalogimport.New(pool, client).Bootstrap(ctx, *target, *publish)
	if err != nil {
		log.Fatalf("catalog bootstrap failed (job %s): %v", result.JobID, err)
	}
	for _, request := range result.Requests {
		fmt.Printf("request=%d segment=%s offset=%d received=%d inserted=%d updated=%d skipped=%d response=%s database_delta=%s\n",
			request.Number, request.Segment, request.Offset, request.Received, request.Inserted, request.Updated,
			request.Skipped, formatBytes(request.ResponseBytes), formatBytes(request.DatabaseBytes))
	}
	fmt.Printf("catalog bootstrap completed: job=%s inserted=%d updated=%d skipped=%d requests=%d published=%t\n",
		result.JobID, result.Imported, result.Updated, result.Skipped, len(result.Requests), *publish)
}

func formatBytes(value int64) string {
	const unit = int64(1024)
	if value > -unit && value < unit {
		return fmt.Sprintf("%d B", value)
	}
	divisor := unit
	exponent := 0
	for absolute(value) >= divisor*unit && exponent < 4 {
		divisor *= unit
		exponent++
	}
	return fmt.Sprintf("%.2f %ciB", float64(value)/float64(divisor), "KMGTPE"[exponent])
}

func absolute(value int64) int64 {
	if value < 0 {
		return -value
	}
	return value
}
