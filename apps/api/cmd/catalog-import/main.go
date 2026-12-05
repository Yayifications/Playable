package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yayifications/playable/apps/api/internal/catalogtransfer"
	"github.com/yayifications/playable/apps/api/internal/dbmigrate"
)

func main() {
	input := flag.String("input", "", "path to a versioned catalog JSON file")
	dryRun := flag.Bool("dry-run", false, "validate the artifact and destination, then roll back")
	timeout := flag.Duration("timeout", 20*time.Minute, "maximum import duration")
	flag.Parse()
	if *input == "" {
		log.Fatal("-input is required")
	}
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	document, checksum, err := catalogtransfer.LoadFile(*input)
	if err != nil {
		log.Fatal(err)
	}
	if err := dbmigrate.Up(databaseURL); err != nil {
		log.Fatal(err)
	}
	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	result, err := catalogtransfer.Import(ctx, pool, document, catalogtransfer.ImportOptions{DryRun: *dryRun})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("catalog import completed: file=%s sha256=%s dry_run=%t games=%d images=%d platforms=%d game_platforms=%d aliases=%d sources=%d\n",
		*input, checksum, *dryRun, result.Games, result.Images, result.Platforms, result.GamePlatforms, result.Aliases, result.Sources)
}
