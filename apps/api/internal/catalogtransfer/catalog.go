package catalogtransfer

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	Format       = "playable-catalog"
	Version      = 1
	MaxFileBytes = 512 << 20
)

type Document struct {
	Format        string         `json:"format"`
	Version       int            `json:"version"`
	Games         []Game         `json:"games"`
	Images        []GameImage    `json:"images"`
	Platforms     []Platform     `json:"platforms"`
	GamePlatforms []GamePlatform `json:"gamePlatforms"`
	Aliases       []GameAlias    `json:"aliases"`
	Sources       []GameSource   `json:"sources"`
}

type Game struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	ReleaseDate    string `json:"releaseDate"`
	Developer      string `json:"developer"`
	Publisher      string `json:"publisher"`
	CoverImagePath string `json:"coverImagePath"`
	CatalogStatus  string `json:"catalogStatus"`
	CreatedAt      string `json:"createdAt"`
	UpdatedAt      string `json:"updatedAt"`
}

type GameImage struct {
	ID         string  `json:"id"`
	GameID     string  `json:"gameId"`
	ImagePath  string  `json:"imagePath"`
	Position   int32   `json:"position"`
	Provider   *string `json:"provider"`
	ExternalID *string `json:"externalId"`
	SourceURL  *string `json:"sourceUrl"`
}

type Platform struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	IGDBID *int64 `json:"igdbId"`
}

type GamePlatform struct {
	GameID     string `json:"gameId"`
	PlatformID string `json:"platformId"`
}

type GameAlias struct {
	GameID string `json:"gameId"`
	Name   string `json:"name"`
}

type GameSource struct {
	Provider    string          `json:"provider"`
	ExternalID  string          `json:"externalId"`
	GameID      string          `json:"gameId"`
	SourceURL   *string         `json:"sourceUrl"`
	Checksum    *string         `json:"checksum"`
	RetrievedAt string          `json:"retrievedAt"`
	RawPayload  json.RawMessage `json:"rawPayload"`
}

type Result struct {
	Games         int
	Images        int
	Platforms     int
	GamePlatforms int
	Aliases       int
	Sources       int
	SHA256        string
}

type ImportOptions struct {
	DryRun bool
}

func Export(ctx context.Context, pool *pgxpool.Pool) (Document, error) {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return Document{}, fmt.Errorf("begin catalog snapshot: %w", err)
	}
	defer tx.Rollback(ctx)

	document := Document{Format: Format, Version: Version}
	if document.Games, err = readGames(ctx, tx); err != nil {
		return Document{}, err
	}
	if document.Images, err = readImages(ctx, tx); err != nil {
		return Document{}, err
	}
	if document.Platforms, err = readPlatforms(ctx, tx); err != nil {
		return Document{}, err
	}
	if document.GamePlatforms, err = readGamePlatforms(ctx, tx); err != nil {
		return Document{}, err
	}
	if document.Aliases, err = readAliases(ctx, tx); err != nil {
		return Document{}, err
	}
	if document.Sources, err = readSources(ctx, tx); err != nil {
		return Document{}, err
	}
	if err := Validate(document); err != nil {
		return Document{}, fmt.Errorf("validate exported catalog: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Document{}, fmt.Errorf("finish catalog snapshot: %w", err)
	}
	return document, nil
}

func SaveFile(path string, document Document) (Result, error) {
	if err := Validate(document); err != nil {
		return Result{}, err
	}
	if path == "" {
		return Result{}, errors.New("output path is required")
	}
	if _, err := os.Stat(path); err == nil {
		return Result{}, fmt.Errorf("output already exists: %s", path)
	} else if !errors.Is(err, os.ErrNotExist) {
		return Result{}, fmt.Errorf("check output path: %w", err)
	}

	directory := filepath.Dir(path)
	temporary, err := os.CreateTemp(directory, ".playable-catalog-*.tmp")
	if err != nil {
		return Result{}, fmt.Errorf("create temporary export: %w", err)
	}
	temporaryPath := temporary.Name()
	keep := false
	defer func() {
		temporary.Close()
		if !keep {
			_ = os.Remove(temporaryPath)
		}
	}()
	if err := temporary.Chmod(0o600); err != nil {
		return Result{}, fmt.Errorf("protect temporary export: %w", err)
	}

	hash := sha256.New()
	writer := bufio.NewWriter(io.MultiWriter(temporary, hash))
	encoder := json.NewEncoder(writer)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(document); err != nil {
		return Result{}, fmt.Errorf("encode catalog export: %w", err)
	}
	if err := writer.Flush(); err != nil {
		return Result{}, fmt.Errorf("flush catalog export: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		return Result{}, fmt.Errorf("sync catalog export: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return Result{}, fmt.Errorf("close catalog export: %w", err)
	}
	if err := os.Rename(temporaryPath, path); err != nil {
		return Result{}, fmt.Errorf("publish catalog export: %w", err)
	}
	keep = true
	result := resultFor(document)
	result.SHA256 = hex.EncodeToString(hash.Sum(nil))
	return result, nil
}

func LoadFile(path string) (Document, string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return Document{}, "", fmt.Errorf("inspect catalog export: %w", err)
	}
	if info.Size() > MaxFileBytes {
		return Document{}, "", fmt.Errorf("catalog export exceeds %d bytes", MaxFileBytes)
	}
	file, err := os.Open(path)
	if err != nil {
		return Document{}, "", fmt.Errorf("open catalog export: %w", err)
	}
	defer file.Close()

	hash := sha256.New()
	decoder := json.NewDecoder(io.TeeReader(file, hash))
	decoder.DisallowUnknownFields()
	var document Document
	if err := decoder.Decode(&document); err != nil {
		return Document{}, "", fmt.Errorf("decode catalog export: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return Document{}, "", errors.New("catalog export contains multiple JSON values")
		}
		return Document{}, "", fmt.Errorf("finish decoding catalog export: %w", err)
	}
	if err := Validate(document); err != nil {
		return Document{}, "", err
	}
	return document, hex.EncodeToString(hash.Sum(nil)), nil
}

func Import(ctx context.Context, pool *pgxpool.Pool, document Document, options ImportOptions) (Result, error) {
	if err := Validate(document); err != nil {
		return Result{}, err
	}
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
	if err != nil {
		return Result{}, fmt.Errorf("begin catalog import: %w", err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('playable.catalog-transfer', 0))`); err != nil {
		return Result{}, fmt.Errorf("lock catalog import: %w", err)
	}

	if err := importGames(ctx, tx, document.Games); err != nil {
		return Result{}, err
	}
	if err := importImages(ctx, tx, document.Images); err != nil {
		return Result{}, err
	}
	if err := importPlatforms(ctx, tx, document.Platforms); err != nil {
		return Result{}, err
	}
	if err := importGamePlatforms(ctx, tx, document.GamePlatforms); err != nil {
		return Result{}, err
	}
	if err := importAliases(ctx, tx, document.Aliases); err != nil {
		return Result{}, err
	}
	if err := importSources(ctx, tx, document.Sources); err != nil {
		return Result{}, err
	}
	if options.DryRun {
		if err := tx.Rollback(ctx); err != nil {
			return Result{}, fmt.Errorf("roll back catalog import dry run: %w", err)
		}
		return resultFor(document), nil
	}
	if err := tx.Commit(ctx); err != nil {
		return Result{}, fmt.Errorf("commit catalog import: %w", err)
	}
	return resultFor(document), nil
}

func Validate(document Document) error {
	if document.Format != Format {
		return fmt.Errorf("unsupported catalog format %q", document.Format)
	}
	if document.Version != Version {
		return fmt.Errorf("unsupported catalog version %d", document.Version)
	}
	if len(document.Games) == 0 {
		return errors.New("catalog export contains no games")
	}

	gameIDs := make(map[string]struct{}, len(document.Games))
	gameNames := make(map[string]struct{}, len(document.Games))
	for index, game := range document.Games {
		if err := validUUID(game.ID); err != nil {
			return fmt.Errorf("games[%d].id: %w", index, err)
		}
		if _, exists := gameIDs[game.ID]; exists {
			return fmt.Errorf("duplicate game id %s", game.ID)
		}
		if strings.TrimSpace(game.Name) == "" || strings.TrimSpace(game.Description) == "" || strings.TrimSpace(game.CoverImagePath) == "" {
			return fmt.Errorf("game %s has empty required metadata", game.ID)
		}
		if _, exists := gameNames[game.Name]; exists {
			return fmt.Errorf("duplicate game name %q", game.Name)
		}
		if _, err := time.Parse("2006-01-02", game.ReleaseDate); err != nil {
			return fmt.Errorf("game %s has invalid release date: %w", game.ID, err)
		}
		if game.CatalogStatus != "draft" && game.CatalogStatus != "published" {
			return fmt.Errorf("game %s has invalid catalog status %q", game.ID, game.CatalogStatus)
		}
		if err := validTimestamp(game.CreatedAt); err != nil {
			return fmt.Errorf("game %s createdAt: %w", game.ID, err)
		}
		if err := validTimestamp(game.UpdatedAt); err != nil {
			return fmt.Errorf("game %s updatedAt: %w", game.ID, err)
		}
		gameIDs[game.ID] = struct{}{}
		gameNames[game.Name] = struct{}{}
	}

	platformIDs := make(map[string]struct{}, len(document.Platforms))
	platformNames := make(map[string]struct{}, len(document.Platforms))
	for index, platform := range document.Platforms {
		if err := validUUID(platform.ID); err != nil {
			return fmt.Errorf("platforms[%d].id: %w", index, err)
		}
		if strings.TrimSpace(platform.Name) == "" {
			return fmt.Errorf("platform %s has an empty name", platform.ID)
		}
		if _, exists := platformIDs[platform.ID]; exists {
			return fmt.Errorf("duplicate platform id %s", platform.ID)
		}
		if _, exists := platformNames[platform.Name]; exists {
			return fmt.Errorf("duplicate platform name %q", platform.Name)
		}
		platformIDs[platform.ID] = struct{}{}
		platformNames[platform.Name] = struct{}{}
	}

	imageIDs := make(map[string]struct{}, len(document.Images))
	imageKeys := make(map[string]struct{}, len(document.Images))
	for index, image := range document.Images {
		if err := validUUID(image.ID); err != nil {
			return fmt.Errorf("images[%d].id: %w", index, err)
		}
		if _, exists := gameIDs[image.GameID]; !exists {
			return fmt.Errorf("image %s references unknown game %s", image.ID, image.GameID)
		}
		if strings.TrimSpace(image.ImagePath) == "" {
			return fmt.Errorf("image %s has an empty path", image.ID)
		}
		if _, exists := imageIDs[image.ID]; exists {
			return fmt.Errorf("duplicate image id %s", image.ID)
		}
		key := image.GameID + "\x00" + image.ImagePath
		if _, exists := imageKeys[key]; exists {
			return fmt.Errorf("duplicate image path %q for game %s", image.ImagePath, image.GameID)
		}
		imageIDs[image.ID] = struct{}{}
		imageKeys[key] = struct{}{}
	}

	gamePlatformKeys := make(map[string]struct{}, len(document.GamePlatforms))
	for _, relation := range document.GamePlatforms {
		if _, exists := gameIDs[relation.GameID]; !exists {
			return fmt.Errorf("game-platform relation references unknown game %s", relation.GameID)
		}
		if _, exists := platformIDs[relation.PlatformID]; !exists {
			return fmt.Errorf("game-platform relation references unknown platform %s", relation.PlatformID)
		}
		key := relation.GameID + "\x00" + relation.PlatformID
		if _, exists := gamePlatformKeys[key]; exists {
			return fmt.Errorf("duplicate game-platform relation %s/%s", relation.GameID, relation.PlatformID)
		}
		gamePlatformKeys[key] = struct{}{}
	}

	aliasKeys := make(map[string]struct{}, len(document.Aliases))
	for _, alias := range document.Aliases {
		if _, exists := gameIDs[alias.GameID]; !exists {
			return fmt.Errorf("alias references unknown game %s", alias.GameID)
		}
		if strings.TrimSpace(alias.Name) == "" {
			return fmt.Errorf("game %s has an empty alias", alias.GameID)
		}
		key := alias.GameID + "\x00" + alias.Name
		if _, exists := aliasKeys[key]; exists {
			return fmt.Errorf("duplicate alias %q for game %s", alias.Name, alias.GameID)
		}
		aliasKeys[key] = struct{}{}
	}

	sourceKeys := make(map[string]struct{}, len(document.Sources))
	providerGameKeys := make(map[string]struct{}, len(document.Sources))
	gamesWithSources := make(map[string]struct{}, len(document.Sources))
	for _, source := range document.Sources {
		if _, exists := gameIDs[source.GameID]; !exists {
			return fmt.Errorf("source %s/%s references unknown game %s", source.Provider, source.ExternalID, source.GameID)
		}
		if strings.TrimSpace(source.Provider) == "" || strings.TrimSpace(source.ExternalID) == "" {
			return errors.New("catalog source has an empty provider or external id")
		}
		if err := validTimestamp(source.RetrievedAt); err != nil {
			return fmt.Errorf("source %s/%s retrievedAt: %w", source.Provider, source.ExternalID, err)
		}
		if len(source.RawPayload) == 0 || !json.Valid(source.RawPayload) {
			return fmt.Errorf("source %s/%s has invalid raw payload", source.Provider, source.ExternalID)
		}
		key := source.Provider + "\x00" + source.ExternalID
		if _, exists := sourceKeys[key]; exists {
			return fmt.Errorf("duplicate source %s/%s", source.Provider, source.ExternalID)
		}
		providerGameKey := source.Provider + "\x00" + source.GameID
		if _, exists := providerGameKeys[providerGameKey]; exists {
			return fmt.Errorf("duplicate provider %s for game %s", source.Provider, source.GameID)
		}
		sourceKeys[key] = struct{}{}
		providerGameKeys[providerGameKey] = struct{}{}
		gamesWithSources[source.GameID] = struct{}{}
	}
	for gameID := range gameIDs {
		if _, exists := gamesWithSources[gameID]; !exists {
			return fmt.Errorf("game %s has no provider provenance", gameID)
		}
	}
	return nil
}

func resultFor(document Document) Result {
	return Result{
		Games: len(document.Games), Images: len(document.Images), Platforms: len(document.Platforms),
		GamePlatforms: len(document.GamePlatforms), Aliases: len(document.Aliases), Sources: len(document.Sources),
	}
}

func validUUID(value string) error {
	var id pgtype.UUID
	if err := id.Scan(value); err != nil || !id.Valid {
		if err == nil {
			err = errors.New("invalid UUID")
		}
		return err
	}
	return nil
}

func validTimestamp(value string) error {
	_, err := time.Parse(time.RFC3339Nano, value)
	return err
}

func readGames(ctx context.Context, tx pgx.Tx) ([]Game, error) {
	rows, err := tx.Query(ctx, `SELECT id::text, name, description, release_date::text, developer, publisher,
		cover_image_path, catalog_status,
		to_char(created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"'),
		to_char(updated_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"')
		FROM games
		WHERE catalog_status = 'published' AND EXISTS (SELECT 1 FROM game_sources WHERE game_sources.game_id = games.id)
		ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("read games: %w", err)
	}
	defer rows.Close()
	games, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Game])
	if err != nil {
		return nil, fmt.Errorf("collect games: %w", err)
	}
	return games, nil
}

func readImages(ctx context.Context, tx pgx.Tx) ([]GameImage, error) {
	rows, err := tx.Query(ctx, `SELECT image.id::text, image.game_id::text, image.image_path, image.position,
		image.provider, image.external_id, image.source_url
		FROM game_images image
		JOIN games game ON game.id = image.game_id
		WHERE game.catalog_status = 'published' AND EXISTS (SELECT 1 FROM game_sources WHERE game_sources.game_id = game.id)
		ORDER BY image.game_id, image.position, image.id`)
	if err != nil {
		return nil, fmt.Errorf("read game images: %w", err)
	}
	defer rows.Close()
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[GameImage])
	if err != nil {
		return nil, fmt.Errorf("collect game images: %w", err)
	}
	return items, nil
}

func readPlatforms(ctx context.Context, tx pgx.Tx) ([]Platform, error) {
	rows, err := tx.Query(ctx, `SELECT DISTINCT platform.id::text, platform.name, platform.igdb_id
		FROM platforms platform
		JOIN game_platforms relation ON relation.platform_id = platform.id
		JOIN games game ON game.id = relation.game_id
		WHERE game.catalog_status = 'published' AND EXISTS (SELECT 1 FROM game_sources WHERE game_sources.game_id = game.id)
		ORDER BY platform.id::text`)
	if err != nil {
		return nil, fmt.Errorf("read platforms: %w", err)
	}
	defer rows.Close()
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Platform])
	if err != nil {
		return nil, fmt.Errorf("collect platforms: %w", err)
	}
	return items, nil
}

func readGamePlatforms(ctx context.Context, tx pgx.Tx) ([]GamePlatform, error) {
	rows, err := tx.Query(ctx, `SELECT relation.game_id::text, relation.platform_id::text
		FROM game_platforms relation
		JOIN games game ON game.id = relation.game_id
		WHERE game.catalog_status = 'published' AND EXISTS (SELECT 1 FROM game_sources WHERE game_sources.game_id = game.id)
		ORDER BY relation.game_id, relation.platform_id`)
	if err != nil {
		return nil, fmt.Errorf("read game platforms: %w", err)
	}
	defer rows.Close()
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[GamePlatform])
	if err != nil {
		return nil, fmt.Errorf("collect game platforms: %w", err)
	}
	return items, nil
}

func readAliases(ctx context.Context, tx pgx.Tx) ([]GameAlias, error) {
	rows, err := tx.Query(ctx, `SELECT alias.game_id::text, alias.name
		FROM game_aliases alias
		JOIN games game ON game.id = alias.game_id
		WHERE game.catalog_status = 'published' AND EXISTS (SELECT 1 FROM game_sources WHERE game_sources.game_id = game.id)
		ORDER BY alias.game_id, alias.name`)
	if err != nil {
		return nil, fmt.Errorf("read game aliases: %w", err)
	}
	defer rows.Close()
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[GameAlias])
	if err != nil {
		return nil, fmt.Errorf("collect game aliases: %w", err)
	}
	return items, nil
}

func readSources(ctx context.Context, tx pgx.Tx) ([]GameSource, error) {
	rows, err := tx.Query(ctx, `SELECT source.provider, source.external_id, source.game_id::text, source.source_url, source.checksum,
		to_char(source.retrieved_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"'),
		COALESCE(source.raw_payload::text, 'null')
		FROM game_sources source
		JOIN games game ON game.id = source.game_id
		WHERE game.catalog_status = 'published'
		ORDER BY source.provider, source.external_id`)
	if err != nil {
		return nil, fmt.Errorf("read game sources: %w", err)
	}
	defer rows.Close()
	var items []GameSource
	for rows.Next() {
		var item GameSource
		var payload string
		if err := rows.Scan(&item.Provider, &item.ExternalID, &item.GameID, &item.SourceURL, &item.Checksum, &item.RetrievedAt, &payload); err != nil {
			return nil, fmt.Errorf("scan game source: %w", err)
		}
		item.RawPayload = json.RawMessage(payload)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("collect game sources: %w", err)
	}
	return items, nil
}

func importGames(ctx context.Context, tx pgx.Tx, games []Game) error {
	batch := &pgx.Batch{}
	for _, game := range games {
		batch.Queue(`INSERT INTO games (id, name, description, release_date, developer, publisher, cover_image_path, catalog_status, created_at, updated_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
			ON CONFLICT (id) DO UPDATE SET name=EXCLUDED.name, description=EXCLUDED.description, release_date=EXCLUDED.release_date,
			developer=EXCLUDED.developer, publisher=EXCLUDED.publisher, cover_image_path=EXCLUDED.cover_image_path,
			catalog_status=EXCLUDED.catalog_status, created_at=EXCLUDED.created_at, updated_at=EXCLUDED.updated_at
			WHERE ROW(games.name, games.description, games.release_date, games.developer, games.publisher,
				games.cover_image_path, games.catalog_status, games.created_at, games.updated_at)
			IS NOT DISTINCT FROM ROW(EXCLUDED.name, EXCLUDED.description, EXCLUDED.release_date, EXCLUDED.developer,
				EXCLUDED.publisher, EXCLUDED.cover_image_path, EXCLUDED.catalog_status, EXCLUDED.created_at, EXCLUDED.updated_at)`,
			game.ID, game.Name, game.Description, game.ReleaseDate, game.Developer, game.Publisher, game.CoverImagePath,
			game.CatalogStatus, game.CreatedAt, game.UpdatedAt)
	}
	return executeBatch(ctx, tx, batch, len(games), "games")
}

func importImages(ctx context.Context, tx pgx.Tx, images []GameImage) error {
	batch := &pgx.Batch{}
	for _, image := range images {
		batch.Queue(`INSERT INTO game_images (id, game_id, image_path, position, provider, external_id, source_url)
			VALUES ($1,$2,$3,$4,$5,$6,$7) ON CONFLICT (id) DO UPDATE SET game_id=EXCLUDED.game_id,
			image_path=EXCLUDED.image_path, position=EXCLUDED.position, provider=EXCLUDED.provider,
			external_id=EXCLUDED.external_id, source_url=EXCLUDED.source_url
			WHERE ROW(game_images.game_id, game_images.image_path, game_images.position, game_images.provider,
				game_images.external_id, game_images.source_url)
			IS NOT DISTINCT FROM ROW(EXCLUDED.game_id, EXCLUDED.image_path, EXCLUDED.position, EXCLUDED.provider,
				EXCLUDED.external_id, EXCLUDED.source_url)`, image.ID, image.GameID, image.ImagePath,
			image.Position, image.Provider, image.ExternalID, image.SourceURL)
	}
	return executeBatch(ctx, tx, batch, len(images), "game images")
}

func importPlatforms(ctx context.Context, tx pgx.Tx, platforms []Platform) error {
	batch := &pgx.Batch{}
	for _, platform := range platforms {
		batch.Queue(`INSERT INTO platforms (id, name, igdb_id) VALUES ($1,$2,$3)
			ON CONFLICT (id) DO UPDATE SET name=EXCLUDED.name, igdb_id=EXCLUDED.igdb_id
			WHERE ROW(platforms.name, platforms.igdb_id) IS NOT DISTINCT FROM ROW(EXCLUDED.name, EXCLUDED.igdb_id)`,
			platform.ID, platform.Name, platform.IGDBID)
	}
	return executeBatch(ctx, tx, batch, len(platforms), "platforms")
}

func importGamePlatforms(ctx context.Context, tx pgx.Tx, relations []GamePlatform) error {
	batch := &pgx.Batch{}
	for _, relation := range relations {
		batch.Queue(`INSERT INTO game_platforms (game_id, platform_id) VALUES ($1,$2)
			ON CONFLICT (game_id, platform_id) DO UPDATE SET game_id=EXCLUDED.game_id`, relation.GameID, relation.PlatformID)
	}
	return executeBatch(ctx, tx, batch, len(relations), "game-platform relations")
}

func importAliases(ctx context.Context, tx pgx.Tx, aliases []GameAlias) error {
	batch := &pgx.Batch{}
	for _, alias := range aliases {
		batch.Queue(`INSERT INTO game_aliases (game_id, name) VALUES ($1,$2)
			ON CONFLICT (game_id, name) DO UPDATE SET name=EXCLUDED.name`, alias.GameID, alias.Name)
	}
	return executeBatch(ctx, tx, batch, len(aliases), "game aliases")
}

func importSources(ctx context.Context, tx pgx.Tx, sources []GameSource) error {
	batch := &pgx.Batch{}
	for _, source := range sources {
		batch.Queue(`INSERT INTO game_sources (provider, external_id, game_id, source_url, checksum, retrieved_at, raw_payload)
			VALUES ($1,$2,$3,$4,$5,$6,$7::jsonb) ON CONFLICT (provider, external_id) DO UPDATE SET game_id=EXCLUDED.game_id,
			source_url=EXCLUDED.source_url, checksum=EXCLUDED.checksum, retrieved_at=EXCLUDED.retrieved_at,
			raw_payload=EXCLUDED.raw_payload
			WHERE ROW(game_sources.game_id, game_sources.source_url, game_sources.checksum, game_sources.retrieved_at, game_sources.raw_payload)
			IS NOT DISTINCT FROM ROW(EXCLUDED.game_id, EXCLUDED.source_url, EXCLUDED.checksum, EXCLUDED.retrieved_at, EXCLUDED.raw_payload)`,
			source.Provider, source.ExternalID, source.GameID, source.SourceURL,
			source.Checksum, source.RetrievedAt, string(source.RawPayload))
	}
	return executeBatch(ctx, tx, batch, len(sources), "game sources")
}

func executeBatch(ctx context.Context, tx pgx.Tx, batch *pgx.Batch, count int, name string) error {
	if count == 0 {
		return nil
	}
	results := tx.SendBatch(ctx, batch)
	for index := 0; index < count; index++ {
		commandTag, err := results.Exec()
		if err != nil {
			_ = results.Close()
			return fmt.Errorf("import %s row %d: %w", name, index+1, err)
		}
		if commandTag.RowsAffected() != 1 {
			_ = results.Close()
			return fmt.Errorf("import %s row %d: destination contains conflicting data", name, index+1)
		}
	}
	if err := results.Close(); err != nil {
		return fmt.Errorf("finish importing %s: %w", name, err)
	}
	return nil
}
