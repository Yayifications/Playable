-- name: GetGameRecommendation :one
SELECT recommendation
FROM game_recommendations
WHERE identity_id = $1 AND game_id = $2;

-- name: UpsertGameRecommendation :one
INSERT INTO game_recommendations (identity_id, game_id, recommendation)
VALUES ($1, $2, $3)
ON CONFLICT (identity_id, game_id)
DO UPDATE SET recommendation = EXCLUDED.recommendation, updated_at = now()
RETURNING recommendation;

-- name: GetGameRecommendationSummary :one
SELECT
    count(*) FILTER (WHERE recommendation = 'playable')::bigint AS playable_count,
    count(*) FILTER (WHERE recommendation = 'unplayable')::bigint AS unplayable_count
FROM game_recommendations
WHERE game_id = $1;
