package httpapi

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
	api "github.com/yayifications/playable/apps/api"
	"github.com/yayifications/playable/apps/api/internal/game"
)

type RouterConfig struct {
	Environment         string
	WebOrigin           string
	IdentitySecret      string
	InternalProxySecret string
	IdentityStore       IdentityStore
	VoteRateLimit       int
	TagRateLimit        int
}

type recommendationRequest struct {
	Recommendation string `json:"recommendation" binding:"required"`
}
type tagProposalRequest struct {
	Name string `json:"name" binding:"required"`
}
type tagVoteRequest struct {
	Vote string `json:"vote" binding:"required"`
}
type tagReportRequest struct {
	Reason string `json:"reason" binding:"required"`
}

func NewRouter(service *game.Service, config RouterConfig) *gin.Engine {
	if config.Environment != "development" {
		gin.SetMode(gin.ReleaseMode)
	}
	if config.VoteRateLimit <= 0 {
		config.VoteRateLimit = 10
	}
	if config.TagRateLimit <= 0 {
		config.TagRateLimit = 10
	}

	router := gin.New()
	_ = router.SetTrustedProxies(nil)
	router.Use(gin.Logger(), gin.Recovery(), securityHeaders(config.Environment != "development"), cors(config.WebOrigin))
	router.GET("/", health)
	router.GET("/health", health)
	router.GET("/openapi.yaml", openAPISpec)
	router.GET("/docs", swaggerUI)

	manager := identityManager{secret: []byte(config.IdentitySecret), secure: config.Environment != "development", store: config.IdentityStore}
	limiter := newFixedWindowLimiter()
	v1 := router.Group("/api/v1")
	v1.Use(limitRequestBody(), countryAttribution(config.InternalProxySecret), manager.optional())
	v1.GET("/games", searchGames(service))
	v1.GET("/games/:gameID", getGame(service))
	v1.GET("/search-filters", getSearchFilters(service))
	v1.GET("/dashboard", getDashboard(service))

	votes := v1.Group("")
	votes.Use(manager.require(), rateLimit(limiter, "recommendation", config.VoteRateLimit))
	votes.PUT("/games/:gameID/recommendation", putRecommendation(service))

	tags := v1.Group("")
	tags.Use(manager.require(), rateLimit(limiter, "tag", config.TagRateLimit))
	tags.POST("/games/:gameID/tag-proposals", postTagProposal(service))
	tags.PUT("/games/:gameID/mechanics/:tagID/vote", putMechanicVote(service))
	tags.PUT("/games/:gameID/tag-proposals/:proposalID/vote", putTagProposalVote(service))
	tags.POST("/games/:gameID/tag-proposals/:proposalID/reports", postTagProposalReport(service))
	return router
}

func searchGames(service *game.Service) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		limit := int64(20)
		if value := ctx.Query("limit"); value != "" {
			parsed, err := strconv.ParseInt(value, 10, 32)
			if err != nil || parsed < 1 || parsed > 50 {
				writeError(ctx, http.StatusBadRequest, "invalid_limit", "Limit must be between 1 and 50.")
				return
			}
			limit = parsed
		}
		offset := int64(0)
		if value := ctx.Query("offset"); value != "" {
			parsed, err := strconv.ParseInt(value, 10, 32)
			if err != nil || parsed < 0 || parsed > 100000 {
				writeError(ctx, http.StatusBadRequest, "invalid_offset", "Offset must be between 0 and 100000.")
				return
			}
			offset = parsed
		}
		verdict := ctx.Query("verdict")
		if verdict != "" && verdict != "playable" && verdict != "unplayable" {
			writeError(ctx, http.StatusBadRequest, "invalid_verdict", "Verdict must be playable or unplayable.")
			return
		}
		releaseFrom, releaseTo := ctx.Query("releaseFrom"), ctx.Query("releaseTo")
		if !validOptionalDate(releaseFrom) || !validOptionalDate(releaseTo) || (releaseFrom != "" && releaseTo != "" && releaseFrom > releaseTo) {
			writeError(ctx, http.StatusBadRequest, "invalid_release_range", "Release dates must be valid and the start cannot be after the end.")
			return
		}
		platformIDs, ok := queryUUIDs(ctx, "platform")
		if !ok {
			return
		}
		includeTagIDs, ok := queryUUIDs(ctx, "includeTag")
		if !ok {
			return
		}
		excludeTagIDs, ok := queryUUIDs(ctx, "excludeTag")
		if !ok {
			return
		}
		if uuidListsOverlap(includeTagIDs, excludeTagIDs) {
			writeError(ctx, http.StatusBadRequest, "conflicting_tags", "A tag cannot be both required and excluded.")
			return
		}
		if len(ctx.Query("q")) > 200 || len(ctx.Query("developer")) > 120 || len(ctx.Query("publisher")) > 120 {
			writeError(ctx, http.StatusBadRequest, "filter_too_long", "Search text is too long.")
			return
		}
		results, err := service.Search(ctx.Request.Context(), game.SearchOptions{
			Query: ctx.Query("q"), Developer: ctx.Query("developer"), Publisher: ctx.Query("publisher"),
			ReleaseFrom: releaseFrom, ReleaseTo: releaseTo, Verdict: verdict,
			PlatformIDs: platformIDs, IncludeTagIDs: includeTagIDs, ExcludeTagIDs: excludeTagIDs,
			Limit: int32(limit), Offset: int32(offset),
		})
		if err != nil {
			writeError(ctx, http.StatusInternalServerError, "internal_error", "Games could not be searched.")
			return
		}
		ctx.JSON(http.StatusOK, results)
	}
}

func getSearchFilters(service *game.Service) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		filters, err := service.Filters(ctx.Request.Context())
		if err != nil {
			writeError(ctx, http.StatusInternalServerError, "internal_error", "Search filters could not be loaded.")
			return
		}
		ctx.JSON(http.StatusOK, filters)
	}
}

func getDashboard(service *game.Service) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		dashboard, err := service.Dashboard(ctx.Request.Context())
		if err != nil {
			writeError(ctx, http.StatusInternalServerError, "internal_error", "Dashboard rankings could not be loaded.")
			return
		}
		ctx.JSON(http.StatusOK, dashboard)
	}
}

func validOptionalDate(value string) bool {
	if value == "" {
		return true
	}
	_, err := time.Parse(time.DateOnly, value)
	return err == nil
}

func queryUUIDs(ctx *gin.Context, name string) ([]pgtype.UUID, bool) {
	values := ctx.QueryArray(name)
	if len(values) == 0 {
		return []pgtype.UUID{}, true
	}
	seen := make(map[string]struct{})
	parsed := make([]pgtype.UUID, 0, len(values))
	for _, group := range values {
		for _, value := range strings.Split(group, ",") {
			value = strings.TrimSpace(value)
			if value == "" {
				continue
			}
			if _, exists := seen[value]; exists {
				continue
			}
			var id pgtype.UUID
			if err := id.Scan(value); err != nil || !id.Valid {
				writeError(ctx, http.StatusBadRequest, "invalid_"+name, name+" must contain UUID values.")
				return nil, false
			}
			seen[value] = struct{}{}
			parsed = append(parsed, id)
			if len(parsed) > 50 {
				writeError(ctx, http.StatusBadRequest, "too_many_"+name, "No more than 50 values are allowed per filter.")
				return nil, false
			}
		}
	}
	return parsed, true
}

func uuidListsOverlap(first, second []pgtype.UUID) bool {
	seen := make(map[[16]byte]struct{}, len(first))
	for _, value := range first {
		seen[value.Bytes] = struct{}{}
	}
	for _, value := range second {
		if _, exists := seen[value.Bytes]; exists {
			return true
		}
	}
	return false
}

func putMechanicVote(service *game.Service) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		gameID, ok := pathUUID(ctx, "gameID")
		if !ok {
			return
		}
		tagID, ok := namedPathUUID(ctx, "tagID", "invalid_tag_id", "Mechanic ID must be a UUID.")
		if !ok {
			return
		}
		identity, ok := requiredIdentity(ctx)
		if !ok {
			return
		}
		var request tagVoteRequest
		if !bindJSON(ctx, &request) {
			if !ctx.Writer.Written() {
				writeError(ctx, http.StatusBadRequest, "invalid_vote", "Vote must be support, oppose, or neutral.")
			}
			return
		}
		if request.Vote != "support" && request.Vote != "oppose" && request.Vote != "neutral" {
			writeError(ctx, http.StatusBadRequest, "invalid_vote", "Vote must be support, oppose, or neutral.")
			return
		}
		mechanic, err := service.SetMechanicVote(ctx.Request.Context(), gameID, tagID, identity, request.Vote, requestCountry(ctx))
		if errors.Is(err, game.ErrMechanicNotFound) {
			writeError(ctx, http.StatusNotFound, "mechanic_not_found", "Confirmed mechanic not found.")
			return
		}
		if err != nil {
			writeError(ctx, http.StatusInternalServerError, "internal_error", "The mechanic vote could not be updated.")
			return
		}
		ctx.JSON(http.StatusOK, mechanic)
	}
}

func health(ctx *gin.Context) { ctx.JSON(http.StatusOK, gin.H{"status": "ok"}) }

func openAPISpec(ctx *gin.Context) {
	ctx.Data(http.StatusOK, "application/yaml; charset=utf-8", api.OpenAPISpec)
}

func swaggerUI(ctx *gin.Context) {
	ctx.Header("Cache-Control", "no-store")
	ctx.Data(http.StatusOK, "text/html; charset=utf-8", []byte(`<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Playable API documentation</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
  <style>body { margin: 0; background: #fafafa; }</style>
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    SwaggerUIBundle({
      url: "/openapi.yaml",
      dom_id: "#swagger-ui",
      deepLinking: true,
      displayRequestDuration: true,
      persistAuthorization: true
    });
  </script>
</body>
</html>`))
}

func getGame(service *game.Service) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		gameID, ok := pathUUID(ctx, "gameID")
		if !ok {
			return
		}
		identity, _ := contextIdentity(ctx)
		detail, err := service.Get(ctx.Request.Context(), gameID, identity)
		if errors.Is(err, game.ErrNotFound) {
			writeError(ctx, http.StatusNotFound, "game_not_found", "Game not found.")
			return
		}
		if err != nil {
			writeError(ctx, http.StatusInternalServerError, "internal_error", "The game could not be loaded.")
			return
		}
		ctx.JSON(http.StatusOK, detail)
	}
}

func putRecommendation(service *game.Service) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		gameID, ok := pathUUID(ctx, "gameID")
		if !ok {
			return
		}
		identity, ok := requiredIdentity(ctx)
		if !ok {
			return
		}
		var request recommendationRequest
		if !bindJSON(ctx, &request) {
			if !ctx.Writer.Written() {
				writeError(ctx, http.StatusBadRequest, "invalid_request", "A recommendation is required.")
			}
			return
		}
		if request.Recommendation != "playable" && request.Recommendation != "unplayable" {
			writeError(ctx, http.StatusBadRequest, "invalid_recommendation", "Recommendation must be playable or unplayable.")
			return
		}
		result, err := service.Recommend(ctx.Request.Context(), gameID, identity, request.Recommendation, requestCountry(ctx))
		if err != nil {
			writeError(ctx, http.StatusInternalServerError, "internal_error", "The recommendation could not be saved.")
			return
		}
		ctx.JSON(http.StatusOK, result)
	}
}

func postTagProposal(service *game.Service) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		gameID, ok := pathUUID(ctx, "gameID")
		if !ok {
			return
		}
		identity, ok := requiredIdentity(ctx)
		if !ok {
			return
		}
		var request tagProposalRequest
		if !bindJSON(ctx, &request) {
			if !ctx.Writer.Written() {
				writeError(ctx, http.StatusBadRequest, "invalid_request", "A tag name is required.")
			}
			return
		}
		proposal, err := service.ProposeTag(ctx.Request.Context(), gameID, identity, request.Name, requestCountry(ctx))
		switch {
		case errors.Is(err, game.ErrNotFound):
			writeError(ctx, http.StatusNotFound, "game_not_found", "Game not found.")
		case errors.Is(err, game.ErrInvalidTag):
			writeError(ctx, http.StatusBadRequest, "invalid_tag", "Use 2–40 characters and at most 5 words: letters, numbers, spaces, and hyphens only.")
		case errors.Is(err, game.ErrBlockedTag):
			writeError(ctx, http.StatusBadRequest, "blocked_tag", "That proposal cannot be accepted. Use a neutral mechanic name without spoilers or inappropriate language.")
		case errors.Is(err, game.ErrTagAlreadyConfirmed):
			writeError(ctx, http.StatusConflict, "tag_already_confirmed", "That tag is already confirmed for this game.")
		case err != nil:
			writeError(ctx, http.StatusInternalServerError, "internal_error", "The tag proposal could not be saved.")
		default:
			ctx.JSON(http.StatusCreated, proposal)
		}
	}
}

func putTagProposalVote(service *game.Service) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		gameID, ok := pathUUID(ctx, "gameID")
		if !ok {
			return
		}
		proposalID, ok := proposalPathUUID(ctx)
		if !ok {
			return
		}
		identity, ok := requiredIdentity(ctx)
		if !ok {
			return
		}
		var request tagVoteRequest
		if !bindJSON(ctx, &request) {
			if !ctx.Writer.Written() {
				writeError(ctx, http.StatusBadRequest, "invalid_vote", "Vote must be support, oppose, or neutral.")
			}
			return
		}
		if request.Vote != "support" && request.Vote != "oppose" && request.Vote != "neutral" {
			writeError(ctx, http.StatusBadRequest, "invalid_vote", "Vote must be support, oppose, or neutral.")
			return
		}
		proposal, err := service.SetTagProposalVote(ctx.Request.Context(), gameID, proposalID, identity, request.Vote, requestCountry(ctx))
		if errors.Is(err, game.ErrTagProposalNotFound) {
			writeError(ctx, http.StatusNotFound, "tag_proposal_not_found", "Tag proposal not found.")
			return
		}
		if err != nil {
			writeError(ctx, http.StatusInternalServerError, "internal_error", "The tag proposal vote could not be updated.")
			return
		}
		ctx.JSON(http.StatusOK, proposal)
	}
}

func postTagProposalReport(service *game.Service) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		gameID, ok := pathUUID(ctx, "gameID")
		if !ok {
			return
		}
		proposalID, ok := proposalPathUUID(ctx)
		if !ok {
			return
		}
		identity, ok := requiredIdentity(ctx)
		if !ok {
			return
		}
		var request tagReportRequest
		if !bindJSON(ctx, &request) {
			if !ctx.Writer.Written() {
				writeError(ctx, http.StatusBadRequest, "invalid_report_reason", "Reason must be spoiler or inappropriate.")
			}
			return
		}
		if request.Reason != "spoiler" && request.Reason != "inappropriate" {
			writeError(ctx, http.StatusBadRequest, "invalid_report_reason", "Reason must be spoiler or inappropriate.")
			return
		}
		result, err := service.ReportTagProposal(ctx.Request.Context(), gameID, proposalID, identity, request.Reason)
		if errors.Is(err, game.ErrTagProposalNotFound) {
			writeError(ctx, http.StatusNotFound, "tag_proposal_not_found", "Tag proposal not found.")
			return
		}
		if err != nil {
			writeError(ctx, http.StatusInternalServerError, "internal_error", "The report could not be saved.")
			return
		}
		ctx.JSON(http.StatusOK, result)
	}
}

func pathUUID(ctx *gin.Context, name string) (pgtype.UUID, bool) {
	value, err := parseUUID(ctx.Param(name))
	if err != nil {
		writeError(ctx, http.StatusBadRequest, "invalid_game_id", "Game ID must be a UUID.")
		return pgtype.UUID{}, false
	}
	return value, true
}
func proposalPathUUID(ctx *gin.Context) (pgtype.UUID, bool) {
	return namedPathUUID(ctx, "proposalID", "invalid_proposal_id", "Proposal ID must be a UUID.")
}
func namedPathUUID(ctx *gin.Context, name, code, message string) (pgtype.UUID, bool) {
	value, err := parseUUID(ctx.Param(name))
	if err != nil {
		writeError(ctx, http.StatusBadRequest, code, message)
		return pgtype.UUID{}, false
	}
	return value, true
}
func parseUUID(value string) (pgtype.UUID, error) {
	var parsed pgtype.UUID
	if err := parsed.Scan(value); err != nil || !parsed.Valid {
		return pgtype.UUID{}, errors.New("invalid UUID")
	}
	return parsed, nil
}
func writeError(ctx *gin.Context, status int, code, message string) {
	ctx.JSON(status, gin.H{"error": gin.H{"code": code, "message": message}})
}

func cors(origin string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Header("Vary", "Origin")
		requestOrigin := ctx.GetHeader("Origin")
		if requestOrigin != "" && requestOrigin != origin {
			securityEvent("cross_origin_request_rejected", "method", ctx.Request.Method)
			writeError(ctx, http.StatusForbidden, "origin_not_allowed", "The request origin is not allowed.")
			ctx.Abort()
			return
		}
		if requestOrigin == origin {
			ctx.Header("Access-Control-Allow-Origin", origin)
			ctx.Header("Access-Control-Allow-Credentials", "true")
			ctx.Header("Access-Control-Allow-Headers", "Content-Type")
			ctx.Header("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
		}
		if ctx.Request.Method == http.MethodOptions {
			ctx.AbortWithStatus(http.StatusNoContent)
			return
		}
		ctx.Next()
	}
}
