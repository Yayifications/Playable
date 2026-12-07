-- name: GetGameRecommendation :one
SELECT recommendation
FROM game_recommendations
WHERE identity_id = $1 AND game_id = $2;

-- name: UpsertGameRecommendation :one
WITH saved AS (
    INSERT INTO game_recommendations (identity_id, game_id, recommendation, country_code)
    VALUES (sqlc.arg(identity_id), sqlc.arg(game_id), sqlc.arg(recommendation), NULLIF(sqlc.arg(country_code)::text, ''))
    ON CONFLICT (identity_id, game_id) DO UPDATE
    SET recommendation = EXCLUDED.recommendation,
        country_code = EXCLUDED.country_code,
        updated_at = now()
    WHERE game_recommendations.recommendation IS DISTINCT FROM EXCLUDED.recommendation
    RETURNING recommendation
)
SELECT recommendation FROM saved
UNION ALL
SELECT recommendation FROM game_recommendations
WHERE identity_id = sqlc.arg(identity_id) AND game_id = sqlc.arg(game_id)
  AND NOT EXISTS (SELECT 1 FROM saved)
LIMIT 1;

-- name: GetGameRecommendationSummary :one
SELECT
    count(*) FILTER (WHERE recommendation = 'playable')::bigint AS playable_count,
    count(*) FILTER (WHERE recommendation = 'unplayable')::bigint AS unplayable_count
FROM game_recommendations
WHERE game_id = $1;
