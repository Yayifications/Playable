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

	if _, err := queries.UpsertGameRecommendation(ctx, UpsertGameRecommendationParams{IdentityID: identityID, GameID: games[0], Recommendation: "playable", CountryCode: "SV"}); err != nil {
		t.Fatal(err)
	}
	var eventCount int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM game_recommendation_events WHERE identity_id = $1`, identityID).Scan(&eventCount); err != nil || eventCount != 1 {
		t.Fatalf("events after first choice = %d, %v", eventCount, err)
	}
	if _, err := queries.UpsertGameRecommendation(ctx, UpsertGameRecommendationParams{IdentityID: identityID, GameID: games[0], Recommendation: "playable", CountryCode: "US"}); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM game_recommendation_events WHERE identity_id = $1`, identityID).Scan(&eventCount); err != nil || eventCount != 1 {
		t.Fatalf("events after repeated choice = %d, %v", eventCount, err)
	}
	var currentCountry, eventCountry string
	if err := tx.QueryRow(ctx, `SELECT country_code FROM game_recommendations WHERE identity_id = $1 AND game_id = $2`, identityID, games[0]).Scan(&currentCountry); err != nil || currentCountry != "SV" {
		t.Fatalf("country after repeated choice = %q, %v", currentCountry, err)
	}
	if _, err := queries.UpsertGameRecommendation(ctx, UpsertGameRecommendationParams{IdentityID: identityID, GameID: games[0], Recommendation: "unplayable", CountryCode: "US"}); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM game_recommendation_events WHERE identity_id = $1`, identityID).Scan(&eventCount); err != nil || eventCount != 2 {
		t.Fatalf("events after changed choice = %d, %v", eventCount, err)
	}
	if err := tx.QueryRow(ctx, `SELECT country_code FROM game_recommendation_events WHERE identity_id = $1 ORDER BY id DESC LIMIT 1`, identityID).Scan(&eventCountry); err != nil || eventCountry != "US" {
		t.Fatalf("changed recommendation event country = %q, %v", eventCountry, err)
	}

	if _, err := queries.SetGameMechanicVote(ctx, SetGameMechanicVoteParams{GameID: games[0], TagID: tagID, IdentityID: identityID, Vote: 1, CountryCode: "SV"}); err != nil {
		t.Fatal(err)
	}
	if _, err := queries.SetGameMechanicVote(ctx, SetGameMechanicVoteParams{GameID: games[0], TagID: tagID, IdentityID: identityID, Vote: 1, CountryCode: "US"}); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `SELECT count(*), max(country_code) FROM game_tag_vote_events WHERE identity_id = $1 AND tag_id = $2`, identityID, tagID).Scan(&eventCount, &eventCountry); err != nil || eventCount != 1 || eventCountry != "SV" {
		t.Fatalf("repeated mechanic vote events = %d, country = %q, %v", eventCount, eventCountry, err)
	}
	if _, err := queries.SetGameMechanicVote(ctx, SetGameMechanicVoteParams{GameID: games[0], TagID: tagID, IdentityID: identityID, Vote: 0, CountryCode: "US"}); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM game_tag_vote_events WHERE identity_id = $1 AND tag_id = $2`, identityID, tagID).Scan(&eventCount); err != nil || eventCount != 2 {
		t.Fatalf("neutral mechanic vote events = %d, %v", eventCount, err)
	}

	proposal, err := queries.UpsertTagProposalVote(ctx, UpsertTagProposalVoteParams{
		GameID: games[1], Name: "Country integration mechanic", NormalizedName: "country integration mechanic",
		IdentityID: identityID, CountryCode: "SV",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := queries.UpsertTagProposalVote(ctx, UpsertTagProposalVoteParams{
		GameID: games[1], Name: "Country integration mechanic", NormalizedName: "country integration mechanic",
		IdentityID: identityID, CountryCode: "US",
	}); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `SELECT count(*), max(country_code) FROM tag_proposal_vote_events WHERE identity_id = $1 AND proposal_id = $2`, identityID, proposal.ID).Scan(&eventCount, &eventCountry); err != nil || eventCount != 1 || eventCountry != "SV" {
		t.Fatalf("repeated proposal vote events = %d, country = %q, %v", eventCount, eventCountry, err)
	}
	if _, err := queries.SetTagProposalVote(ctx, SetTagProposalVoteParams{
		ProposalID: proposal.ID, GameID: games[1], IdentityID: identityID, Vote: -1,
		ApprovalMargin: 5, CountryCode: "US",
	}); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM tag_proposal_vote_events WHERE identity_id = $1 AND proposal_id = $2`, identityID, proposal.ID).Scan(&eventCount); err != nil || eventCount != 2 {
		t.Fatalf("changed proposal vote events = %d, %v", eventCount, err)
	}
	monthly, err := queries.ListMostInteractedGamesThisMonth(ctx)
	if err != nil || len(monthly) == 0 {
		t.Fatalf("monthly dashboard = %#v, %v", monthly, err)
	}
}
