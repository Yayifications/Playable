package database

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestDiscoveryFiltersAndRecommendationEvents(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	connection, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close(ctx)
	tx, err := connection.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)

	var games []pgtype.UUID
	rows, err := tx.Query(ctx, `SELECT id FROM games WHERE catalog_status = 'published' ORDER BY id LIMIT 2`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var id pgtype.UUID
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		games = append(games, id)
	}
	rows.Close()
	if len(games) != 2 {
		t.Fatal("integration test requires two published games")
	}

	var tagID, identityID pgtype.UUID
	if err := tx.QueryRow(ctx, `SELECT gen_random_uuid()`).Scan(&tagID); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `SELECT gen_random_uuid()`).Scan(&identityID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO tags (id, name) VALUES ($1, $2)`, tagID, "Discovery integration tag"); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO game_tags (game_id, tag_id) VALUES ($1, $2)`, games[0], tagID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO participation_identities (id) VALUES ($1)`, identityID); err != nil {
		t.Fatal(err)
	}

	queries := New(tx)
	base := SearchGamesParams{PlatformIds: []pgtype.UUID{}, IncludeTagIds: []pgtype.UUID{}, ExcludeTagIds: []pgtype.UUID{}, ResultLimit: 20}
	withTag := base
	withTag.IncludeTagIds = []pgtype.UUID{tagID}
	results, err := queries.SearchGames(ctx, withTag)
	if err != nil || len(results) != 1 || results[0].ID.Bytes != games[0].Bytes {
		t.Fatalf("required tag search = %#v, %v", results, err)
	}

	withoutTag := base
	withoutTag.ExcludeTagIds = []pgtype.UUID{tagID}
	results, err = queries.SearchGames(ctx, withoutTag)
	if err != nil {
		t.Fatal(err)
	}
	for _, result := range results {
		if result.ID.Bytes == games[0].Bytes {
			t.Fatal("excluded tag returned its attached game")
		}
	}

	if _, err := queries.UpsertGameRecommendation(ctx, UpsertGameRecommendationParams{IdentityID: identityID, GameID: games[0], Recommendation: "playable"}); err != nil {
		t.Fatal(err)
	}
	var eventCount int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM game_recommendation_events WHERE identity_id = $1`, identityID).Scan(&eventCount); err != nil || eventCount != 1 {
		t.Fatalf("events after first choice = %d, %v", eventCount, err)
	}
	if _, err := queries.UpsertGameRecommendation(ctx, UpsertGameRecommendationParams{IdentityID: identityID, GameID: games[0], Recommendation: "playable"}); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM game_recommendation_events WHERE identity_id = $1`, identityID).Scan(&eventCount); err != nil || eventCount != 1 {
		t.Fatalf("events after repeated choice = %d, %v", eventCount, err)
	}
	if _, err := queries.UpsertGameRecommendation(ctx, UpsertGameRecommendationParams{IdentityID: identityID, GameID: games[0], Recommendation: "unplayable"}); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM game_recommendation_events WHERE identity_id = $1`, identityID).Scan(&eventCount); err != nil || eventCount != 2 {
		t.Fatalf("events after changed choice = %d, %v", eventCount, err)
	}
	monthly, err := queries.ListMostInteractedGamesThisMonth(ctx)
	if err != nil || len(monthly) == 0 {
		t.Fatalf("monthly dashboard = %#v, %v", monthly, err)
	}
}
