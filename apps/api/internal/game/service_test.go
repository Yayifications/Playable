package game

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/yayifications/playable/apps/api/internal/database"
)

type fakeQueries struct {
	recommendation string
	upsertCalls    int
	confirmedTag   bool
	proposal       database.GetTagProposalStateRow
	mechanicVote   int16
}

func (f *fakeQueries) GetGame(context.Context, pgtype.UUID) (database.GetGameRow, error) {
	return database.GetGameRow{ID: mustUUID("22222222-2222-2222-2222-222222222222"), Name: "Echoes of Aster", Description: "Description", ReleaseDate: pgtype.Date{Time: time.Date(2026, 10, 14, 0, 0, 0, 0, time.UTC), Valid: true}, Developer: "Northstar Arcade", Publisher: "Lantern Field Publishing", CoverImagePath: "/cover.svg"}, nil
}
func (f *fakeQueries) SearchGames(context.Context, database.SearchGamesParams) ([]database.SearchGamesRow, error) {
	return []database.SearchGamesRow{{ID: mustUUID("22222222-2222-2222-2222-222222222222"), Name: "Echoes of Aster", ReleaseDate: pgtype.Date{Time: time.Date(2026, 10, 14, 0, 0, 0, 0, time.UTC), Valid: true}, Developer: "Northstar Arcade", Publisher: "Lantern Field Publishing", CoverImagePath: "/cover.svg"}}, nil
}
func (f *fakeQueries) ListSearchPlatforms(context.Context) ([]database.ListSearchPlatformsRow, error) {
	return []database.ListSearchPlatformsRow{{ID: mustUUID("55555555-5555-5555-5555-555555555555"), Name: "PC"}}, nil
}
func (f *fakeQueries) ListSearchTags(context.Context) ([]database.Tag, error) {
	return []database.Tag{{ID: mustUUID("44444444-4444-4444-4444-444444444444"), Name: "Turn-based combat"}}, nil
}
func (f *fakeQueries) ListRecentlyInteractedGames(context.Context) ([]database.ListRecentlyInteractedGamesRow, error) {
	return []database.ListRecentlyInteractedGamesRow{{ID: mustUUID("22222222-2222-2222-2222-222222222222"), Name: "Echoes of Aster", CoverImagePath: "/cover.svg", PlayableCount: 2}}, nil
}
func (f *fakeQueries) ListTopPlayableGames(context.Context) ([]database.ListTopPlayableGamesRow, error) {
	return []database.ListTopPlayableGamesRow{{ID: mustUUID("22222222-2222-2222-2222-222222222222"), Name: "Echoes of Aster", CoverImagePath: "/cover.svg", PlayableCount: 2}}, nil
}
func (f *fakeQueries) ListTopUnplayableGames(context.Context) ([]database.ListTopUnplayableGamesRow, error) {
	return nil, nil
}
func (f *fakeQueries) ListMostInteractedGamesThisMonth(context.Context) ([]database.ListMostInteractedGamesThisMonthRow, error) {
	return []database.ListMostInteractedGamesThisMonthRow{{ID: mustUUID("22222222-2222-2222-2222-222222222222"), Name: "Echoes of Aster", CoverImagePath: "/cover.svg", PlayableCount: 2}}, nil
}
func (f *fakeQueries) ListGameImages(context.Context, pgtype.UUID) ([]string, error) {
	return []string{"/scene.svg"}, nil
}
func (f *fakeQueries) ListGamePlatforms(context.Context, pgtype.UUID) ([]string, error) {
	return []string{"PC"}, nil
}
func (f *fakeQueries) ListGameMechanics(context.Context, database.ListGameMechanicsParams) ([]database.ListGameMechanicsRow, error) {
	return []database.ListGameMechanicsRow{{ID: mustUUID("44444444-4444-4444-4444-444444444444"), Name: "Turn-based combat", CurrentVote: f.mechanicVote}}, nil
}
func (f *fakeQueries) SetGameMechanicVote(_ context.Context, p database.SetGameMechanicVoteParams) (database.SetGameMechanicVoteRow, error) {
	f.mechanicVote = p.Vote
	return database.SetGameMechanicVoteRow{ID: mustUUID("44444444-4444-4444-4444-444444444444"), Name: "Turn-based combat", CurrentVote: f.mechanicVote, Status: "confirmed"}, nil
}
func (f *fakeQueries) DeleteStaleTagProposals(context.Context, pgtype.UUID) error { return nil }
func (f *fakeQueries) ListGameTagProposals(context.Context, database.ListGameTagProposalsParams) ([]database.ListGameTagProposalsRow, error) {
	return nil, nil
}
func (f *fakeQueries) GetGameRecommendation(context.Context, database.GetGameRecommendationParams) (string, error) {
	if f.recommendation == "" {
		return "", pgx.ErrNoRows
	}
	return f.recommendation, nil
}
func (f *fakeQueries) GetGameRecommendationSummary(context.Context, pgtype.UUID) (database.GetGameRecommendationSummaryRow, error) {
	row := database.GetGameRecommendationSummaryRow{}
	if f.recommendation == "playable" {
		row.PlayableCount = 1
	}
	if f.recommendation == "unplayable" {
		row.UnplayableCount = 1
	}
	return row, nil
}
func (f *fakeQueries) GameHasConfirmedTag(context.Context, database.GameHasConfirmedTagParams) (bool, error) {
	return f.confirmedTag, nil
}
func (f *fakeQueries) GetTagProposalState(context.Context, database.GetTagProposalStateParams) (database.GetTagProposalStateRow, error) {
	return f.proposal, nil
}
func (f *fakeQueries) ReportTagProposal(context.Context, database.ReportTagProposalParams) (int64, error) {
	f.proposal.Status = "hidden"
	return 1, nil
}
func (f *fakeQueries) SetTagProposalVote(_ context.Context, p database.SetTagProposalVoteParams) (int64, error) {
	f.proposal.CurrentVote = p.Vote
	return 1, nil
}
func (f *fakeQueries) UpsertGameRecommendation(_ context.Context, p database.UpsertGameRecommendationParams) (string, error) {
	f.upsertCalls++
	f.recommendation = p.Recommendation
	return p.Recommendation, nil
}
func (f *fakeQueries) UpsertTagProposalVote(_ context.Context, p database.UpsertTagProposalVoteParams) (database.UpsertTagProposalVoteRow, error) {
	return database.UpsertTagProposalVoteRow{ID: mustUUID("33333333-3333-3333-3333-333333333333"), Name: p.Name, Score: 1, CurrentVote: 1, Status: "pending"}, nil
}

func TestGetIncludesSavedRecommendation(t *testing.T) {
	service := NewService(&fakeQueries{recommendation: "playable"})
	detail, err := service.Get(context.Background(), mustUUID("22222222-2222-2222-2222-222222222222"), mustUUID("11111111-1111-1111-1111-111111111111"))
	if err != nil || detail.Recommendation == nil || *detail.Recommendation != "playable" {
		t.Fatalf("Get() = %#v, %v", detail, err)
	}
}

func TestRecommendReplacesExistingSelection(t *testing.T) {
	queries := &fakeQueries{recommendation: "playable"}
	service := NewService(queries)
	result, err := service.Recommend(context.Background(), mustUUID("22222222-2222-2222-2222-222222222222"), mustUUID("11111111-1111-1111-1111-111111111111"), "unplayable")
	if err != nil || result.Recommendation != "unplayable" || queries.upsertCalls != 1 {
		t.Fatalf("Recommend() = %#v, %v", result, err)
	}
}

func TestSetMechanicVoteCanOpposeConfirmedMechanic(t *testing.T) {
	queries := &fakeQueries{}
	service := NewService(queries)
	mechanic, err := service.SetMechanicVote(context.Background(), mustUUID("22222222-2222-2222-2222-222222222222"), mustUUID("44444444-4444-4444-4444-444444444444"), mustUUID("11111111-1111-1111-1111-111111111111"), "oppose")
	if err != nil || mechanic.CurrentVote != "oppose" || queries.mechanicVote != -1 {
		t.Fatalf("SetMechanicVote() = %#v, %v", mechanic, err)
	}
}

func TestProposeTagNormalizesAndStartsWithSupport(t *testing.T) {
	proposal, err := NewService(&fakeQueries{}).ProposeTag(context.Background(), mustUUID("22222222-2222-2222-2222-222222222222"), mustUUID("11111111-1111-1111-1111-111111111111"), "  Dialogue   choices  ")
	if err != nil || proposal.Name != "Dialogue choices" || proposal.CurrentVote != "support" {
		t.Fatalf("ProposeTag() = %#v, %v", proposal, err)
	}
}

func TestProposeTagRejectsInvalidAndBlockedContent(t *testing.T) {
	service := NewService(&fakeQueries{})
	for _, test := range []struct {
		name     string
		expected error
	}{
		{"one two three four five six", ErrInvalidTag}, {"visit https-link", ErrInvalidTag}, {"porn mechanic", ErrBlockedTag},
	} {
		_, err := service.ProposeTag(context.Background(), mustUUID("22222222-2222-2222-2222-222222222222"), mustUUID("11111111-1111-1111-1111-111111111111"), test.name)
		if !errors.Is(err, test.expected) {
			t.Fatalf("ProposeTag(%q) error = %v", test.name, err)
		}
	}
}

func TestSetTagProposalVoteSupportsOpposesAndClears(t *testing.T) {
	queries := &fakeQueries{proposal: database.GetTagProposalStateRow{ID: mustUUID("33333333-3333-3333-3333-333333333333"), Name: "Dialogue choices", Status: "pending"}}
	service := NewService(queries)
	for _, expected := range []string{"support", "oppose", "neutral"} {
		proposal, err := service.SetTagProposalVote(context.Background(), mustUUID("22222222-2222-2222-2222-222222222222"), queries.proposal.ID, mustUUID("11111111-1111-1111-1111-111111111111"), expected)
		if err != nil || proposal.CurrentVote != expected {
			t.Fatalf("SetTagProposalVote(%s) = %#v, %v", expected, proposal, err)
		}
	}
}

func TestRecommendRejectsUnknownValue(t *testing.T) {
	queries := &fakeQueries{}
	_, err := NewService(queries).Recommend(context.Background(), mustUUID("22222222-2222-2222-2222-222222222222"), mustUUID("11111111-1111-1111-1111-111111111111"), "ten-out-of-ten")
	if err == nil || queries.upsertCalls != 0 {
		t.Fatal("unknown recommendation was accepted")
	}
}

func TestDashboardUsesOnlyBinaryVerdicts(t *testing.T) {
	dashboard, err := NewService(&fakeQueries{}).Dashboard(context.Background())
	if err != nil || len(dashboard.MostInteracted) != 1 || dashboard.MostInteracted[0].CommunityVerdict == nil || *dashboard.MostInteracted[0].CommunityVerdict != "playable" {
		t.Fatalf("Dashboard() = %#v, %v", dashboard, err)
	}
}

func mustUUID(value string) pgtype.UUID {
	var parsed pgtype.UUID
	if err := parsed.Scan(value); err != nil {
		panic(err)
	}
	return parsed
}
