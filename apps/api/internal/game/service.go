package game

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/yayifications/playable/apps/api/internal/database"
	"golang.org/x/text/unicode/norm"
)

var (
	ErrNotFound            = errors.New("game not found")
	ErrInvalidTag          = errors.New("tag must contain 2 to 40 characters, at most 5 words, and only letters, numbers, spaces, or hyphens")
	ErrBlockedTag          = errors.New("tag contains blocked content")
	ErrTagAlreadyConfirmed = errors.New("tag is already confirmed for this game")
	ErrTagProposalNotFound = errors.New("pending tag proposal not found")
	ErrMechanicNotFound    = errors.New("confirmed mechanic not found")
)

type Queries interface {
	GetGame(context.Context, pgtype.UUID) (database.GetGameRow, error)
	SearchGames(context.Context, database.SearchGamesParams) ([]database.SearchGamesRow, error)
	ListGameImages(context.Context, pgtype.UUID) ([]string, error)
	ListGamePlatforms(context.Context, pgtype.UUID) ([]string, error)
	ListGameMechanics(context.Context, database.ListGameMechanicsParams) ([]database.ListGameMechanicsRow, error)
	ListGameTagProposals(context.Context, database.ListGameTagProposalsParams) ([]database.ListGameTagProposalsRow, error)
	ListMostInteractedGamesThisMonth(context.Context) ([]database.ListMostInteractedGamesThisMonthRow, error)
	ListRecentlyInteractedGames(context.Context) ([]database.ListRecentlyInteractedGamesRow, error)
	ListSearchPlatforms(context.Context) ([]database.ListSearchPlatformsRow, error)
	ListSearchTags(context.Context) ([]database.Tag, error)
	ListTopPlayableGames(context.Context) ([]database.ListTopPlayableGamesRow, error)
	ListTopUnplayableGames(context.Context) ([]database.ListTopUnplayableGamesRow, error)
	DeleteStaleTagProposals(context.Context, pgtype.UUID) error
	GetGameRecommendation(context.Context, database.GetGameRecommendationParams) (string, error)
	GetGameRecommendationSummary(context.Context, pgtype.UUID) (database.GetGameRecommendationSummaryRow, error)
	GameHasConfirmedTag(context.Context, database.GameHasConfirmedTagParams) (bool, error)
	GetTagProposalState(context.Context, database.GetTagProposalStateParams) (database.GetTagProposalStateRow, error)
	ReportTagProposal(context.Context, database.ReportTagProposalParams) (int64, error)
	SetTagProposalVote(context.Context, database.SetTagProposalVoteParams) (int64, error)
	SetGameMechanicVote(context.Context, database.SetGameMechanicVoteParams) (database.SetGameMechanicVoteRow, error)
	UpsertGameRecommendation(context.Context, database.UpsertGameRecommendationParams) (string, error)
	UpsertTagProposalVote(context.Context, database.UpsertTagProposalVoteParams) (database.UpsertTagProposalVoteRow, error)
}

type Config struct {
	TagApprovalThreshold int64
	TagReportThreshold   int64
}

type Service struct {
	queries           Queries
	approvalThreshold int64
	reportThreshold   int64
}

type Detail struct {
	ID               string        `json:"id"`
	Name             string        `json:"name"`
	Description      string        `json:"description"`
	ReleaseDate      string        `json:"releaseDate"`
	Developer        string        `json:"developer"`
	Publisher        string        `json:"publisher"`
	CoverImagePath   string        `json:"coverImagePath"`
	Images           []string      `json:"images"`
	Platforms        []string      `json:"platforms"`
	Tags             []Mechanic    `json:"tags"`
	TagProposals     []TagProposal `json:"tagProposals"`
	Recommendation   *string       `json:"recommendation"`
	CommunityVerdict *string       `json:"communityVerdict"`
}

type Mechanic struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	CurrentVote string `json:"currentVote"`
	Status      string `json:"status"`
}

type TagProposal struct {
	ID                        string `json:"id"`
	Name                      string `json:"name"`
	CurrentVote               string `json:"currentVote"`
	ReportedByCurrentIdentity bool   `json:"reportedByCurrentIdentity"`
	Status                    string `json:"status"`
}

type RecommendationResult struct {
	Recommendation   string  `json:"recommendation"`
	CommunityVerdict *string `json:"communityVerdict"`
}

type SearchResult struct {
	ID               string  `json:"id"`
	Name             string  `json:"name"`
	ReleaseDate      string  `json:"releaseDate"`
	Developer        string  `json:"developer"`
	Publisher        string  `json:"publisher"`
	CoverImagePath   string  `json:"coverImagePath"`
	CommunityVerdict *string `json:"communityVerdict"`
}

type SearchResults struct {
	Items   []SearchResult `json:"items"`
	Offset  int32          `json:"offset"`
	HasMore bool           `json:"hasMore"`
}

type SearchOptions struct {
	Query, Developer, Publisher, ReleaseFrom, ReleaseTo, Verdict string
	PlatformIDs, IncludeTagIDs, ExcludeTagIDs                    []pgtype.UUID
	Limit, Offset                                                int32
}

type FilterOption struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type SearchFilters struct {
	Platforms []FilterOption `json:"platforms"`
	Tags      []FilterOption `json:"tags"`
}

type DashboardGame struct {
	ID               string  `json:"id"`
	Name             string  `json:"name"`
	CoverImagePath   string  `json:"coverImagePath"`
	CommunityVerdict *string `json:"communityVerdict"`
}

type Dashboard struct {
	Recent         []DashboardGame `json:"recent"`
	TopPlayable    []DashboardGame `json:"topPlayable"`
	TopUnplayable  []DashboardGame `json:"topUnplayable"`
	MostInteracted []DashboardGame `json:"mostInteractedThisMonth"`
}

type TagReportResult struct {
	Hidden bool `json:"hidden"`
}

func NewService(queries Queries, configs ...Config) *Service {
	config := Config{TagApprovalThreshold: 5, TagReportThreshold: 3}
	if len(configs) > 0 {
		config = configs[0]
	}
	return &Service{
		queries: queries, approvalThreshold: config.TagApprovalThreshold, reportThreshold: config.TagReportThreshold,
	}
}

func (service *Service) Search(ctx context.Context, options SearchOptions) (SearchResults, error) {
	options.Query = strings.TrimSpace(options.Query)
	options.Developer = strings.TrimSpace(options.Developer)
	options.Publisher = strings.TrimSpace(options.Publisher)
	if options.Limit < 1 || options.Limit > 50 {
		options.Limit = 20
	}
	if options.Offset < 0 {
		options.Offset = 0
	}
	rows, err := service.queries.SearchGames(ctx, database.SearchGamesParams{
		Query: options.Query, Developer: options.Developer, Publisher: options.Publisher,
		ReleaseFrom: options.ReleaseFrom, ReleaseTo: options.ReleaseTo, Verdict: options.Verdict,
		PlatformIds: options.PlatformIDs, IncludeTagIds: options.IncludeTagIDs, ExcludeTagIds: options.ExcludeTagIDs,
		ResultLimit: options.Limit + 1, ResultOffset: options.Offset,
	})
	if err != nil {
		return SearchResults{}, fmt.Errorf("search games: %w", err)
	}
	hasMore := len(rows) > int(options.Limit)
	if hasMore {
		rows = rows[:options.Limit]
	}
	items := make([]SearchResult, 0, len(rows))
	for _, row := range rows {
		items = append(items, SearchResult{
			ID: uuidString(row.ID), Name: row.Name, ReleaseDate: row.ReleaseDate.Time.Format(time.DateOnly),
			Developer: row.Developer, Publisher: row.Publisher, CoverImagePath: row.CoverImagePath,
			CommunityVerdict: verdictFromCounts(row.PlayableCount, row.UnplayableCount),
		})
	}
	return SearchResults{Items: items, Offset: options.Offset, HasMore: hasMore}, nil
}

func (service *Service) Filters(ctx context.Context) (SearchFilters, error) {
	platformRows, err := service.queries.ListSearchPlatforms(ctx)
	if err != nil {
		return SearchFilters{}, fmt.Errorf("list search platforms: %w", err)
	}
	tagRows, err := service.queries.ListSearchTags(ctx)
	if err != nil {
		return SearchFilters{}, fmt.Errorf("list search tags: %w", err)
	}
	filters := SearchFilters{Platforms: make([]FilterOption, 0, len(platformRows)), Tags: make([]FilterOption, 0, len(tagRows))}
	for _, row := range platformRows {
		filters.Platforms = append(filters.Platforms, FilterOption{ID: uuidString(row.ID), Name: row.Name})
	}
	for _, row := range tagRows {
		filters.Tags = append(filters.Tags, FilterOption{ID: uuidString(row.ID), Name: row.Name})
	}
	return filters, nil
}

func (service *Service) Dashboard(ctx context.Context) (Dashboard, error) {
	recentRows, err := service.queries.ListRecentlyInteractedGames(ctx)
	if err != nil {
		return Dashboard{}, fmt.Errorf("list recent interactions: %w", err)
	}
	playableRows, err := service.queries.ListTopPlayableGames(ctx)
	if err != nil {
		return Dashboard{}, fmt.Errorf("list top playable games: %w", err)
	}
	unplayableRows, err := service.queries.ListTopUnplayableGames(ctx)
	if err != nil {
		return Dashboard{}, fmt.Errorf("list top unplayable games: %w", err)
	}
	monthRows, err := service.queries.ListMostInteractedGamesThisMonth(ctx)
	if err != nil {
		return Dashboard{}, fmt.Errorf("list monthly interactions: %w", err)
	}
	dashboard := Dashboard{
		Recent: make([]DashboardGame, 0, len(recentRows)), TopPlayable: make([]DashboardGame, 0, len(playableRows)),
		TopUnplayable: make([]DashboardGame, 0, len(unplayableRows)), MostInteracted: make([]DashboardGame, 0, len(monthRows)),
	}
	for _, row := range recentRows {
		dashboard.Recent = append(dashboard.Recent, dashboardGame(row.ID, row.Name, row.CoverImagePath, row.PlayableCount, row.UnplayableCount))
	}
	for _, row := range playableRows {
		dashboard.TopPlayable = append(dashboard.TopPlayable, dashboardGame(row.ID, row.Name, row.CoverImagePath, row.PlayableCount, row.UnplayableCount))
	}
	for _, row := range unplayableRows {
		dashboard.TopUnplayable = append(dashboard.TopUnplayable, dashboardGame(row.ID, row.Name, row.CoverImagePath, row.PlayableCount, row.UnplayableCount))
	}
	for _, row := range monthRows {
		dashboard.MostInteracted = append(dashboard.MostInteracted, dashboardGame(row.ID, row.Name, row.CoverImagePath, row.PlayableCount, row.UnplayableCount))
	}
	return dashboard, nil
}

func (service *Service) Get(ctx context.Context, gameID, identityID pgtype.UUID) (Detail, error) {
	row, err := service.queries.GetGame(ctx, gameID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Detail{}, ErrNotFound
	}
	if err != nil {
		return Detail{}, fmt.Errorf("get game: %w", err)
	}

	images, err := service.queries.ListGameImages(ctx, gameID)
	if err != nil {
		return Detail{}, fmt.Errorf("list game images: %w", err)
	}
	platforms, err := service.queries.ListGamePlatforms(ctx, gameID)
	if err != nil {
		return Detail{}, fmt.Errorf("list game platforms: %w", err)
	}
	mechanicRows, err := service.queries.ListGameMechanics(ctx, database.ListGameMechanicsParams{GameID: gameID, IdentityID: identityID})
	if err != nil {
		return Detail{}, fmt.Errorf("list game tags: %w", err)
	}
	tags := make([]Mechanic, 0, len(mechanicRows))
	for _, mechanic := range mechanicRows {
		tags = append(tags, Mechanic{ID: uuidString(mechanic.ID), Name: mechanic.Name, CurrentVote: voteName(mechanic.CurrentVote), Status: "confirmed"})
	}
	if err := service.queries.DeleteStaleTagProposals(ctx, gameID); err != nil {
		return Detail{}, fmt.Errorf("delete stale tag proposals: %w", err)
	}
	proposalRows, err := service.queries.ListGameTagProposals(ctx, database.ListGameTagProposalsParams{GameID: gameID, IdentityID: identityID})
	if err != nil {
		return Detail{}, fmt.Errorf("list game tag proposals: %w", err)
	}
	tagProposals := make([]TagProposal, 0, len(proposalRows))
	for _, proposal := range proposalRows {
		tagProposals = append(tagProposals, TagProposal{
			ID: uuidString(proposal.ID), Name: proposal.Name, CurrentVote: voteName(proposal.CurrentVote),
			ReportedByCurrentIdentity: proposal.ReportedByCurrentIdentity, Status: "pending",
		})
	}

	var recommendation *string
	value, err := service.queries.GetGameRecommendation(ctx, database.GetGameRecommendationParams{IdentityID: identityID, GameID: gameID})
	if err == nil {
		recommendation = &value
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return Detail{}, fmt.Errorf("get recommendation: %w", err)
	}
	summary, err := service.queries.GetGameRecommendationSummary(ctx, gameID)
	if err != nil {
		return Detail{}, fmt.Errorf("get recommendation summary: %w", err)
	}

	return Detail{
		ID: uuidString(row.ID), Name: row.Name, Description: row.Description,
		ReleaseDate: row.ReleaseDate.Time.Format(time.DateOnly), Developer: row.Developer,
		Publisher: row.Publisher, CoverImagePath: row.CoverImagePath, Images: images,
		Platforms: platforms, Tags: tags, TagProposals: tagProposals,
		Recommendation: recommendation, CommunityVerdict: verdictFromSummary(summary),
	}, nil
}

func (service *Service) SetMechanicVote(ctx context.Context, gameID, tagID, identityID pgtype.UUID, vote string, countryCode ...string) (Mechanic, error) {
	voteValue, valid := map[string]int16{"support": 1, "oppose": -1, "neutral": 0}[vote]
	if !valid {
		return Mechanic{}, ErrInvalidTag
	}
	row, err := service.queries.SetGameMechanicVote(ctx, database.SetGameMechanicVoteParams{
		GameID: gameID, TagID: tagID, IdentityID: identityID, Vote: voteValue, CountryCode: optionalCountry(countryCode),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Mechanic{}, ErrMechanicNotFound
	}
	if err != nil {
		return Mechanic{}, fmt.Errorf("set confirmed mechanic vote: %w", err)
	}
	return Mechanic{ID: uuidString(row.ID), Name: row.Name, CurrentVote: voteName(row.CurrentVote), Status: row.Status}, nil
}

func (service *Service) Recommend(ctx context.Context, gameID, identityID pgtype.UUID, value string, countryCode ...string) (RecommendationResult, error) {
	if value != "playable" && value != "unplayable" {
		return RecommendationResult{}, fmt.Errorf("recommendation must be playable or unplayable")
	}
	recommendation, err := service.queries.UpsertGameRecommendation(ctx, database.UpsertGameRecommendationParams{
		IdentityID: identityID, GameID: gameID, Recommendation: value, CountryCode: optionalCountry(countryCode),
	})
	if err != nil {
		return RecommendationResult{}, fmt.Errorf("save recommendation: %w", err)
	}
	summary, err := service.queries.GetGameRecommendationSummary(ctx, gameID)
	if err != nil {
		return RecommendationResult{}, fmt.Errorf("get recommendation summary: %w", err)
	}
	return RecommendationResult{Recommendation: recommendation, CommunityVerdict: verdictFromSummary(summary)}, nil
}

func (service *Service) ProposeTag(ctx context.Context, gameID, identityID pgtype.UUID, name string, countryCode ...string) (TagProposal, error) {
	cleanName, normalizedName, err := validateTag(name)
	if err != nil {
		return TagProposal{}, err
	}
	if _, err := service.queries.GetGame(ctx, gameID); errors.Is(err, pgx.ErrNoRows) {
		return TagProposal{}, ErrNotFound
	} else if err != nil {
		return TagProposal{}, fmt.Errorf("get game: %w", err)
	}
	confirmed, err := service.queries.GameHasConfirmedTag(ctx, database.GameHasConfirmedTagParams{GameID: gameID, Name: normalizedName})
	if err != nil {
		return TagProposal{}, fmt.Errorf("check confirmed tag: %w", err)
	}
	if confirmed {
		return TagProposal{}, ErrTagAlreadyConfirmed
	}
	if err := service.queries.DeleteStaleTagProposals(ctx, gameID); err != nil {
		return TagProposal{}, fmt.Errorf("delete stale tag proposals: %w", err)
	}

	proposal, err := service.queries.UpsertTagProposalVote(ctx, database.UpsertTagProposalVoteParams{
		GameID: gameID, Name: cleanName, NormalizedName: normalizedName, IdentityID: identityID, CountryCode: optionalCountry(countryCode),
	})
	if err != nil {
		return TagProposal{}, fmt.Errorf("save tag proposal: %w", err)
	}
	return proposalFromRow(proposal.ID, proposal.Name, proposal.CurrentVote, proposal.ReportedByCurrentIdentity, proposal.Status), nil
}

func (service *Service) SetTagProposalVote(ctx context.Context, gameID, proposalID, identityID pgtype.UUID, vote string, countryCode ...string) (TagProposal, error) {
	voteValue, valid := map[string]int16{"support": 1, "oppose": -1, "neutral": 0}[vote]
	if !valid {
		return TagProposal{}, ErrInvalidTag
	}
	affected, err := service.queries.SetTagProposalVote(ctx, database.SetTagProposalVoteParams{
		ProposalID: proposalID, GameID: gameID, IdentityID: identityID, Vote: voteValue,
		ApprovalMargin: service.approvalThreshold,
		CountryCode:    optionalCountry(countryCode),
	})
	if err != nil {
		return TagProposal{}, fmt.Errorf("set tag proposal vote: %w", err)
	}
	if affected == 0 {
		return TagProposal{}, ErrTagProposalNotFound
	}
	proposal, err := service.queries.GetTagProposalState(ctx, database.GetTagProposalStateParams{
		ProposalID: proposalID, GameID: gameID, IdentityID: identityID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return TagProposal{}, ErrTagProposalNotFound
	}
	if err != nil {
		return TagProposal{}, fmt.Errorf("get tag proposal: %w", err)
	}
	return proposalFromRow(proposal.ID, proposal.Name, proposal.CurrentVote, proposal.ReportedByCurrentIdentity, proposal.Status), nil
}

func optionalCountry(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

func (service *Service) ReportTagProposal(ctx context.Context, gameID, proposalID, identityID pgtype.UUID, reason string) (TagReportResult, error) {
	if reason != "spoiler" && reason != "inappropriate" {
		return TagReportResult{}, ErrInvalidTag
	}
	affected, err := service.queries.ReportTagProposal(ctx, database.ReportTagProposalParams{
		ProposalID: proposalID, GameID: gameID, IdentityID: identityID,
		Reason: reason, ReportThreshold: service.reportThreshold,
	})
	if err != nil {
		return TagReportResult{}, fmt.Errorf("report tag proposal: %w", err)
	}
	if affected == 0 {
		return TagReportResult{}, ErrTagProposalNotFound
	}
	proposal, err := service.queries.GetTagProposalState(ctx, database.GetTagProposalStateParams{
		ProposalID: proposalID, GameID: gameID, IdentityID: identityID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return TagReportResult{}, ErrTagProposalNotFound
	}
	if err != nil {
		return TagReportResult{}, fmt.Errorf("get reported tag proposal: %w", err)
	}
	return TagReportResult{Hidden: proposal.Status == "hidden"}, nil
}

var tagPattern = regexp.MustCompile(`^[\p{L}\p{N}]+(?:[ -][\p{L}\p{N}]+)*$`)
var blockedTagWords = map[string]struct{}{
	"fuck": {}, "shit": {}, "porn": {}, "nude": {}, "puta": {}, "puto": {}, "mierda": {},
}

func validateTag(value string) (string, string, error) {
	clean := strings.Join(strings.Fields(norm.NFKC.String(value)), " ")
	if utf8.RuneCountInString(clean) < 2 || utf8.RuneCountInString(clean) > 40 || len(strings.Fields(clean)) > 5 || !tagPattern.MatchString(clean) {
		return "", "", ErrInvalidTag
	}
	lower := strings.ToLower(clean)
	if strings.Contains(lower, "http") || strings.Contains(lower, "www") {
		return "", "", ErrInvalidTag
	}
	for _, word := range strings.FieldsFunc(lower, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) }) {
		if _, blocked := blockedTagWords[word]; blocked {
			return "", "", ErrBlockedTag
		}
	}
	normalized := strings.Join(strings.Fields(strings.ReplaceAll(lower, "-", " ")), " ")
	return clean, normalized, nil
}

func proposalFromRow(id pgtype.UUID, name string, currentVote int16, reported bool, status string) TagProposal {
	return TagProposal{ID: uuidString(id), Name: name, CurrentVote: voteName(currentVote), ReportedByCurrentIdentity: reported, Status: status}
}

func voteName(vote int16) string {
	switch vote {
	case 1:
		return "support"
	case -1:
		return "oppose"
	default:
		return "neutral"
	}
}

func verdictFromSummary(summary database.GetGameRecommendationSummaryRow) *string {
	return verdictFromCounts(summary.PlayableCount, summary.UnplayableCount)
}

func verdictFromCounts(playable, unplayable int64) *string {
	if playable == unplayable {
		return nil
	}
	verdict := "playable"
	if unplayable > playable {
		verdict = "unplayable"
	}
	return &verdict
}

func dashboardGame(id pgtype.UUID, name, cover string, playable, unplayable int64) DashboardGame {
	return DashboardGame{ID: uuidString(id), Name: name, CoverImagePath: cover, CommunityVerdict: verdictFromCounts(playable, unplayable)}
}

func uuidString(value pgtype.UUID) string {
	if !value.Valid {
		return ""
	}
	bytes := value.Bytes
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", bytes[0:4], bytes[4:6], bytes[6:8], bytes[8:10], bytes[10:16])
}
