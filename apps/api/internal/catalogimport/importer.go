package catalogimport

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yayifications/playable/apps/api/internal/igdb"
)

const demoGameID = "22222222-2222-2222-2222-222222222222"

type Importer struct {
	pool   *pgxpool.Pool
	client catalogClient
}

type catalogClient interface {
	FetchCatalogPage(context.Context, string, int, int, time.Time) (igdb.CatalogPage, error)
	FetchPopularGames(context.Context, int) ([]igdb.Game, error)
	FetchRecentReleasePage(context.Context, time.Time, time.Time, int, int) (igdb.CatalogPage, error)
}

type Result struct {
	JobID    string
	Imported int
	Updated  int
	Skipped  int
	Requests []RequestResult
}

type RequestResult struct {
	Number        int
	Segment       string
	Offset        int
	ResponseBytes int64
	Received      int
	Inserted      int
	Updated       int
	Skipped       int
	DatabaseBytes int64
}

type upsertResult int

const (
	upsertInserted upsertResult = iota
	upsertUpdated
	upsertSkipped
)

func New(pool *pgxpool.Pool, client catalogClient) *Importer {
	return &Importer{pool: pool, client: client}
}

func (importer *Importer) RecentSyncDue(ctx context.Context, now time.Time) (bool, error) {
	if _, err := importer.pool.Exec(ctx, `
		UPDATE catalog_import_jobs
		SET status='failed', error_message='worker lease expired', completed_at=now()
		WHERE provider='igdb' AND kind='recent_sync' AND status='running' AND started_at < $1`, now.UTC().Add(-30*time.Minute)); err != nil {
		return false, fmt.Errorf("expire stale recent sync jobs: %w", err)
	}
	dayStart := time.Date(now.UTC().Year(), now.UTC().Month(), now.UTC().Day(), 0, 0, 0, 0, time.UTC)
	var due bool
	if err := importer.pool.QueryRow(ctx, `
		SELECT NOT EXISTS (
			SELECT 1 FROM catalog_import_jobs
			WHERE provider='igdb' AND kind='recent_sync' AND status IN ('running','completed') AND started_at >= $1
		)`, dayStart).Scan(&due); err != nil {
		return false, fmt.Errorf("check recent sync schedule: %w", err)
	}
	return due, nil
}

func (importer *Importer) SyncRecent(ctx context.Context, now time.Time, lookbackDays, limit int) (result Result, returnedErr error) {
	if lookbackDays < 1 || lookbackDays > 365 {
		return result, fmt.Errorf("lookback days must be between 1 and 365")
	}
	if limit < 1 || limit > 5000 {
		return result, fmt.Errorf("recent sync limit must be between 1 and 5000")
	}
	if err := importer.pool.QueryRow(ctx, `
		INSERT INTO catalog_import_jobs (provider, kind, status, requested_count)
		VALUES ('igdb', 'recent_sync', 'running', $1)
		RETURNING id::text`, limit).Scan(&result.JobID); err != nil {
		return result, fmt.Errorf("create recent sync job: %w", err)
	}
	defer func() {
		finalStatus := "completed"
		var message *string
		if returnedErr != nil {
			finalStatus = "failed"
			text := returnedErr.Error()
			message = &text
		}
		_, _ = importer.pool.Exec(context.Background(), `
			UPDATE catalog_import_jobs
			SET status=$2, imported_count=$3, updated_count=$4, skipped_count=$5, error_message=$6, completed_at=now()
			WHERE id=$1`, result.JobID, finalStatus, result.Imported, result.Updated, result.Skipped, message)
	}()

	now = now.UTC()
	since := now.AddDate(0, 0, -lookbackDays)
	requestNumber := 0
	for offset := 0; offset < limit; offset += 500 {
		pageLimit := min(500, limit-offset)
		databaseBefore, err := importer.databaseSize(ctx)
		if err != nil {
			return result, err
		}
		page, err := importer.client.FetchRecentReleasePage(ctx, since, now, offset, pageLimit)
		if err != nil {
			return result, fmt.Errorf("fetch recent releases at offset %d: %w", offset, err)
		}

		requestNumber++
		request := RequestResult{Number: requestNumber, Segment: "recent", Offset: offset, ResponseBytes: page.ResponseBytes, Received: len(page.Games)}
		for _, source := range page.Games {
			outcome, err := importer.upsertGame(ctx, source, "draft", true)
			if err != nil {
				return result, fmt.Errorf("stage recent game %s (%d): %w", source.Name, source.ID, err)
			}
			switch outcome {
			case upsertInserted:
				request.Inserted++
				result.Imported++
			case upsertUpdated:
				request.Updated++
				result.Updated++
			case upsertSkipped:
				request.Skipped++
				result.Skipped++
			}
		}
		databaseAfter, err := importer.databaseSize(ctx)
		if err != nil {
			return result, err
		}
		request.DatabaseBytes = databaseAfter - databaseBefore
		if err := importer.recordRequest(ctx, result.JobID, request); err != nil {
			return result, err
		}
		result.Requests = append(result.Requests, request)
		if len(page.Games) < pageLimit {
			break
		}
	}
	return result, nil
}

func (importer *Importer) Bootstrap(ctx context.Context, target int, publish bool) (result Result, returnedErr error) {
	status := "draft"
	if publish {
		status = "published"
	}
	if err := importer.pool.QueryRow(ctx, `
		INSERT INTO catalog_import_jobs (provider, kind, status, requested_count)
		VALUES ('igdb', 'bootstrap', 'running', $1)
		RETURNING id::text`, target).Scan(&result.JobID); err != nil {
		return result, fmt.Errorf("create import job: %w", err)
	}
	defer func() {
		finalStatus := "completed"
		var message *string
		if returnedErr != nil {
			finalStatus = "failed"
			text := returnedErr.Error()
			message = &text
		}
		_, _ = importer.pool.Exec(context.Background(), `
			UPDATE catalog_import_jobs
			SET status=$2, imported_count=$3, updated_count=$4, skipped_count=$5, error_message=$6, completed_at=now()
			WHERE id=$1`, result.JobID, finalStatus, result.Imported, result.Updated, result.Skipped, message)
	}()

	var existing int
	if err := importer.pool.QueryRow(ctx, `
		SELECT count(*) FROM game_sources source
		JOIN games game ON game.id=source.game_id
		WHERE source.provider='igdb' AND game.catalog_status=$1`, status).Scan(&existing); err != nil {
		return result, fmt.Errorf("count existing catalog: %w", err)
	}
	needed := target - existing
	if needed <= 0 {
		return result, nil
	}

	recentGoal := needed * 30 / 100
	classicGoal := needed * 30 / 100
	segments := []struct {
		name string
		goal int
	}{
		{name: "recent", goal: recentGoal},
		{name: "classic", goal: classicGoal},
		{name: "popular", goal: needed - recentGoal - classicGoal},
	}
	seen := make(map[int64]struct{}, target)
	requestNumber := 0
	for _, segment := range segments {
		insertedInSegment := 0
		for offset := 0; insertedInSegment < segment.goal; offset += 500 {
			databaseBefore, err := importer.databaseSize(ctx)
			if err != nil {
				return result, err
			}
			page, err := importer.client.FetchCatalogPage(ctx, segment.name, offset, 500, time.Now().UTC())
			if err != nil {
				return result, fmt.Errorf("fetch %s catalog page at offset %d: %w", segment.name, offset, err)
			}
			if len(page.Games) == 0 {
				return result, fmt.Errorf("IGDB %s segment was exhausted after %d new games; target was %d", segment.name, insertedInSegment, segment.goal)
			}

			requestNumber++
			request := RequestResult{Number: requestNumber, Segment: segment.name, Offset: offset, ResponseBytes: page.ResponseBytes, Received: len(page.Games)}
			for _, game := range page.Games {
				if insertedInSegment >= segment.goal {
					break
				}
				if _, duplicate := seen[game.ID]; duplicate {
					request.Skipped++
					result.Skipped++
					continue
				}
				seen[game.ID] = struct{}{}
				outcome, err := importer.upsertGame(ctx, game, status, false)
				if err != nil {
					return result, fmt.Errorf("import %s (%d): %w", game.Name, game.ID, err)
				}
				switch outcome {
				case upsertInserted:
					request.Inserted++
					result.Imported++
					insertedInSegment++
				case upsertUpdated:
					request.Updated++
					result.Updated++
				case upsertSkipped:
					request.Skipped++
					result.Skipped++
				}
			}
			databaseAfter, err := importer.databaseSize(ctx)
			if err != nil {
				return result, err
			}
			request.DatabaseBytes = databaseAfter - databaseBefore
			if err := importer.recordRequest(ctx, result.JobID, request); err != nil {
				return result, err
			}
			result.Requests = append(result.Requests, request)
		}
	}
	return result, nil
}

func (importer *Importer) databaseSize(ctx context.Context) (int64, error) {
	var size int64
	if err := importer.pool.QueryRow(ctx, `SELECT pg_database_size(current_database())`).Scan(&size); err != nil {
		return 0, fmt.Errorf("measure database size: %w", err)
	}
	return size, nil
}

func (importer *Importer) recordRequest(ctx context.Context, jobID string, request RequestResult) error {
	_, err := importer.pool.Exec(ctx, `
		INSERT INTO catalog_import_requests
			(job_id, request_number, endpoint, segment, page_offset, response_bytes, received_count,
			 inserted_count, updated_count, skipped_count, database_bytes_delta)
		VALUES ($1,$2,'games',$3,$4,$5,$6,$7,$8,$9,$10)`,
		jobID, request.Number, request.Segment, request.Offset, request.ResponseBytes, request.Received,
		request.Inserted, request.Updated, request.Skipped, request.DatabaseBytes)
	if err != nil {
		return fmt.Errorf("record import request: %w", err)
	}
	return nil
}

func (importer *Importer) Initial(ctx context.Context, limit int, publish, removeDemo bool) (result Result, returnedErr error) {
	status := "draft"
	if publish {
		status = "published"
	}
	if err := importer.pool.QueryRow(ctx, `
		INSERT INTO catalog_import_jobs (provider, kind, status, requested_count)
		VALUES ('igdb', 'initial', 'running', $1)
		RETURNING id::text`, limit).Scan(&result.JobID); err != nil {
		return result, fmt.Errorf("create import job: %w", err)
	}
	defer func() {
		finalStatus := "completed"
		var message *string
		if returnedErr != nil {
			finalStatus = "failed"
			text := returnedErr.Error()
			message = &text
		}
		_, _ = importer.pool.Exec(context.Background(), `
			UPDATE catalog_import_jobs
			SET status = $2, imported_count = $3, skipped_count = $4, error_message = $5, completed_at = now()
			WHERE id = $1`, result.JobID, finalStatus, result.Imported, result.Skipped, message)
	}()

	games, err := importer.client.FetchPopularGames(ctx, limit)
	if err != nil {
		return result, err
	}
	for _, game := range games {
		if _, err := importer.upsertGame(ctx, game, status, false); err != nil {
			return result, fmt.Errorf("import %s (%d): %w", game.Name, game.ID, err)
		}
		result.Imported++
	}
	result.Skipped = limit - result.Imported
	if removeDemo && result.Imported > 0 {
		if _, err := importer.pool.Exec(ctx, `DELETE FROM games WHERE id = $1`, demoGameID); err != nil {
			return result, fmt.Errorf("remove demonstration game: %w", err)
		}
	}
	return result, nil
}

func (importer *Importer) upsertGame(ctx context.Context, source igdb.Game, status string, preservePublished bool) (upsertResult, error) {
	transaction, err := importer.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return upsertSkipped, err
	}
	defer transaction.Rollback(ctx)

	releaseDate := time.Unix(source.FirstReleaseDate, 0).UTC()
	developer, publisher := companyNames(source.InvolvedCompanies)
	description := strings.TrimSpace(source.Summary)
	cover := imageURL("cover_big_2x", source.Cover.ImageID)
	externalID := strconv.FormatInt(source.ID, 10)

	var gameID, existingStatus string
	outcome := upsertUpdated
	err = transaction.QueryRow(ctx, `
		SELECT source.game_id::text, game.catalog_status
		FROM game_sources source
		JOIN games game ON game.id=source.game_id
		WHERE source.provider='igdb' AND source.external_id=$1
		FOR UPDATE OF game`, externalID).Scan(&gameID, &existingStatus)
	switch {
	case err == nil:
		if preservePublished && existingStatus == "published" {
			return upsertSkipped, nil
		}
		_, err = transaction.Exec(ctx, `
			UPDATE games SET name=$2, description=$3, release_date=$4, developer=$5, publisher=$6,
				cover_image_path=$7, catalog_status=$8, updated_at=now()
			WHERE id=$1`, gameID, source.Name, description, releaseDate, developer, publisher, cover, status)
	case errors.Is(err, pgx.ErrNoRows):
		outcome = upsertInserted
		err = transaction.QueryRow(ctx, `
			INSERT INTO games (name, description, release_date, developer, publisher, cover_image_path, catalog_status)
			VALUES ($1,$2,$3,$4,$5,$6,$7)
			ON CONFLICT (name) DO NOTHING
			RETURNING id::text`, source.Name, description, releaseDate, developer, publisher, cover, status).Scan(&gameID)
		if errors.Is(err, pgx.ErrNoRows) {
			return upsertSkipped, nil
		}
	}
	if err != nil {
		return upsertSkipped, err
	}

	raw, err := json.Marshal(source)
	if err != nil {
		return upsertSkipped, err
	}
	if _, err := transaction.Exec(ctx, `
		INSERT INTO game_sources (provider, external_id, game_id, source_url, checksum, retrieved_at, raw_payload)
		VALUES ('igdb',$1,$2,$3,$4,now(),$5)
		ON CONFLICT (provider, external_id) DO UPDATE SET game_id=EXCLUDED.game_id, source_url=EXCLUDED.source_url,
			checksum=EXCLUDED.checksum, retrieved_at=now(), raw_payload=EXCLUDED.raw_payload`,
		externalID, gameID, source.URL, source.Checksum, raw); err != nil {
		return upsertSkipped, err
	}

	if _, err := transaction.Exec(ctx, `DELETE FROM game_aliases WHERE game_id=$1`, gameID); err != nil {
		return upsertSkipped, err
	}
	for _, alias := range source.AlternativeNames {
		name := strings.TrimSpace(alias.Name)
		if name == "" || strings.EqualFold(name, source.Name) {
			continue
		}
		if _, err := transaction.Exec(ctx, `INSERT INTO game_aliases (game_id,name) VALUES ($1,$2) ON CONFLICT DO NOTHING`, gameID, name); err != nil {
			return upsertSkipped, err
		}
	}

	if _, err := transaction.Exec(ctx, `DELETE FROM game_images WHERE game_id=$1 AND provider='igdb'`, gameID); err != nil {
		return upsertSkipped, err
	}
	for index, image := range source.Screenshots {
		if index == 3 {
			break
		}
		if image.ImageID == "" {
			continue
		}
		imagePath := imageURL("720p", image.ImageID)
		if _, err := transaction.Exec(ctx, `
			INSERT INTO game_images (game_id,image_path,position,provider,external_id,source_url)
			VALUES ($1,$2,$3,'igdb',$4,$2) ON CONFLICT (game_id,image_path) DO UPDATE SET position=EXCLUDED.position`,
			gameID, imagePath, index+1, image.ImageID); err != nil {
			return upsertSkipped, err
		}
	}

	if _, err := transaction.Exec(ctx, `DELETE FROM game_platforms WHERE game_id=$1`, gameID); err != nil {
		return upsertSkipped, err
	}
	for _, platform := range source.Platforms {
		name := strings.TrimSpace(platform.Name)
		if name == "" {
			continue
		}
		var platformID string
		if err := transaction.QueryRow(ctx, `
			INSERT INTO platforms (name,igdb_id) VALUES ($1,$2)
			ON CONFLICT (name) DO UPDATE SET igdb_id=EXCLUDED.igdb_id
			RETURNING id::text`, name, platform.ID).Scan(&platformID); err != nil {
			return upsertSkipped, err
		}
		if _, err := transaction.Exec(ctx, `INSERT INTO game_platforms (game_id,platform_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, gameID, platformID); err != nil {
			return upsertSkipped, err
		}
	}
	if err := transaction.Commit(ctx); err != nil {
		return upsertSkipped, err
	}
	return outcome, nil
}

func companyNames(companies []igdb.InvolvedCompany) (string, string) {
	developers := make([]string, 0)
	publishers := make([]string, 0)
	for _, involved := range companies {
		name := strings.TrimSpace(involved.Company.Name)
		if name == "" {
			continue
		}
		if involved.Developer {
			developers = append(developers, name)
		}
		if involved.Publisher {
			publishers = append(publishers, name)
		}
	}
	sort.Strings(developers)
	sort.Strings(publishers)
	if len(developers) == 0 {
		developers = []string{"Unknown developer"}
	}
	if len(publishers) == 0 {
		publishers = []string{"Unknown publisher"}
	}
	return strings.Join(developers, ", "), strings.Join(publishers, ", ")
}

func imageURL(size, imageID string) string {
	return "https://images.igdb.com/igdb/image/upload/t_" + size + "/" + imageID + ".jpg"
}
