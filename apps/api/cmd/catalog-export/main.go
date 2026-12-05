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
	output := flag.String("output", "", "path for the versioned catalog JSON file")
	timeout := flag.Duration("timeout", 10*time.Minute, "maximum export duration")
	flag.Parse()
	if *output == "" {
		log.Fatal("-output is required")
	}
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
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
	document, err := catalogtransfer.Export(ctx, pool)
	if err != nil {
		log.Fatal(err)
	}
	result, err := catalogtransfer.SaveFile(*output, document)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("catalog export completed: file=%s sha256=%s games=%d images=%d platforms=%d game_platforms=%d aliases=%d sources=%d\n",
		*output, result.SHA256, result.Games, result.Images, result.Platforms, result.GamePlatforms, result.Aliases, result.Sources)
}
