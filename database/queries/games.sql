-- name: GetGame :one
SELECT id, name, description, release_date, developer, publisher, cover_image_path
FROM games
WHERE id = $1 AND catalog_status = 'published';

-- name: SearchGames :many
WITH recommendation_counts AS (
    SELECT
        game_id,
        count(*) FILTER (WHERE recommendation = 'playable')::bigint AS playable_count,
        count(*) FILTER (WHERE recommendation = 'unplayable')::bigint AS unplayable_count
    FROM game_recommendations
    GROUP BY game_id
)
SELECT
    g.id,
    g.name,
    g.release_date,
    g.developer,
    g.publisher,
    g.cover_image_path,
    CASE
        WHEN sqlc.arg(query)::text = '' THEN 0::real
        ELSE GREATEST(
            similarity(g.name, sqlc.arg(query)::text),
            COALESCE(MAX(similarity(ga.name, sqlc.arg(query)::text)), 0)
        )
    END AS relevance,
    coalesce(rc.playable_count, 0)::bigint AS playable_count,
    coalesce(rc.unplayable_count, 0)::bigint AS unplayable_count
FROM games g
LEFT JOIN game_aliases ga ON ga.game_id = g.id
LEFT JOIN recommendation_counts rc ON rc.game_id = g.id
WHERE g.catalog_status = 'published'
  AND (
      sqlc.arg(query)::text = ''
      OR g.name ILIKE '%' || sqlc.arg(query)::text || '%'
      OR ga.name ILIKE '%' || sqlc.arg(query)::text || '%'
      OR g.description ILIKE '%' || sqlc.arg(query)::text || '%'
      OR g.developer ILIKE '%' || sqlc.arg(query)::text || '%'
      OR g.publisher ILIKE '%' || sqlc.arg(query)::text || '%'
      OR similarity(g.name, sqlc.arg(query)::text) >= 0.2
      OR similarity(ga.name, sqlc.arg(query)::text) >= 0.2
  )
  AND (sqlc.arg(developer)::text = '' OR g.developer ILIKE '%' || sqlc.arg(developer)::text || '%')
  AND (sqlc.arg(publisher)::text = '' OR g.publisher ILIKE '%' || sqlc.arg(publisher)::text || '%')
  AND (sqlc.arg(release_from)::text = '' OR g.release_date >= sqlc.arg(release_from)::text::date)
  AND (sqlc.arg(release_to)::text = '' OR g.release_date <= sqlc.arg(release_to)::text::date)
  AND (
      cardinality(sqlc.arg(platform_ids)::uuid[]) = 0
      OR EXISTS (
          SELECT 1 FROM game_platforms selected_platform
          WHERE selected_platform.game_id = g.id
            AND selected_platform.platform_id = ANY(sqlc.arg(platform_ids)::uuid[])
      )
  )
  AND (
      cardinality(sqlc.arg(include_tag_ids)::uuid[]) = 0
      OR (
          SELECT count(DISTINCT included_tag.tag_id)
          FROM game_tags included_tag
          WHERE included_tag.game_id = g.id
            AND included_tag.tag_id = ANY(sqlc.arg(include_tag_ids)::uuid[])
      ) = cardinality(sqlc.arg(include_tag_ids)::uuid[])
  )
  AND (
      cardinality(sqlc.arg(exclude_tag_ids)::uuid[]) = 0
      OR NOT EXISTS (
          SELECT 1 FROM game_tags excluded_tag
          WHERE excluded_tag.game_id = g.id
            AND excluded_tag.tag_id = ANY(sqlc.arg(exclude_tag_ids)::uuid[])
      )
  )
  AND (
      sqlc.arg(verdict)::text = ''
      OR (sqlc.arg(verdict)::text = 'playable' AND coalesce(rc.playable_count, 0) > coalesce(rc.unplayable_count, 0))
      OR (sqlc.arg(verdict)::text = 'unplayable' AND coalesce(rc.unplayable_count, 0) > coalesce(rc.playable_count, 0))
  )
GROUP BY g.id, rc.playable_count, rc.unplayable_count
ORDER BY relevance DESC, g.name
LIMIT sqlc.arg(result_limit)
OFFSET sqlc.arg(result_offset);

-- name: ListSearchPlatforms :many
SELECT p.id, p.name
FROM platforms p
WHERE EXISTS (
    SELECT 1
    FROM game_platforms gp
    JOIN games g ON g.id = gp.game_id
    WHERE gp.platform_id = p.id AND g.catalog_status = 'published'
)
ORDER BY p.name;

-- name: ListSearchTags :many
SELECT t.id, t.name
FROM tags t
WHERE EXISTS (
    SELECT 1
    FROM game_tags gt
    JOIN games g ON g.id = gt.game_id
    WHERE gt.tag_id = t.id AND g.catalog_status = 'published'
)
ORDER BY t.name;

-- name: ListRecentlyInteractedGames :many
WITH current_counts AS (
    SELECT game_id,
        count(*) FILTER (WHERE recommendation = 'playable')::bigint AS playable_count,
        count(*) FILTER (WHERE recommendation = 'unplayable')::bigint AS unplayable_count
    FROM game_recommendations
    GROUP BY game_id
), latest_activity AS (
    SELECT game_id, max(created_at) AS last_interaction
    FROM game_recommendation_events
    GROUP BY game_id
)
SELECT g.id, g.name, g.cover_image_path,
    coalesce(c.playable_count, 0)::bigint AS playable_count,
    coalesce(c.unplayable_count, 0)::bigint AS unplayable_count
FROM latest_activity a
JOIN games g ON g.id = a.game_id AND g.catalog_status = 'published'
LEFT JOIN current_counts c ON c.game_id = g.id
ORDER BY a.last_interaction DESC, g.name
LIMIT 10;

-- name: ListTopPlayableGames :many
SELECT g.id, g.name, g.cover_image_path,
    count(*) FILTER (WHERE r.recommendation = 'playable')::bigint AS playable_count,
    count(*) FILTER (WHERE r.recommendation = 'unplayable')::bigint AS unplayable_count
FROM games g
JOIN game_recommendations r ON r.game_id = g.id
WHERE g.catalog_status = 'published'
GROUP BY g.id
HAVING count(*) FILTER (WHERE r.recommendation = 'playable') > 0
ORDER BY playable_count DESC, g.name
LIMIT 10;

-- name: ListTopUnplayableGames :many
SELECT g.id, g.name, g.cover_image_path,
    count(*) FILTER (WHERE r.recommendation = 'playable')::bigint AS playable_count,
    count(*) FILTER (WHERE r.recommendation = 'unplayable')::bigint AS unplayable_count
FROM games g
JOIN game_recommendations r ON r.game_id = g.id
WHERE g.catalog_status = 'published'
GROUP BY g.id
HAVING count(*) FILTER (WHERE r.recommendation = 'unplayable') > 0
ORDER BY unplayable_count DESC, g.name
LIMIT 10;

-- name: ListMostInteractedGamesThisMonth :many
WITH current_counts AS (
    SELECT game_id,
        count(*) FILTER (WHERE recommendation = 'playable')::bigint AS playable_count,
        count(*) FILTER (WHERE recommendation = 'unplayable')::bigint AS unplayable_count
    FROM game_recommendations
    GROUP BY game_id
), monthly_activity AS (
    SELECT game_id, count(*)::bigint AS interaction_count, max(created_at) AS last_interaction
    FROM game_recommendation_events
    WHERE created_at >= date_trunc('month', now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'
    GROUP BY game_id
)
SELECT g.id, g.name, g.cover_image_path,
    coalesce(c.playable_count, 0)::bigint AS playable_count,
    coalesce(c.unplayable_count, 0)::bigint AS unplayable_count
FROM monthly_activity a
JOIN games g ON g.id = a.game_id AND g.catalog_status = 'published'
LEFT JOIN current_counts c ON c.game_id = g.id
ORDER BY a.interaction_count DESC, a.last_interaction DESC, g.name
LIMIT 10;

-- name: ListGameImages :many
SELECT image_path
FROM game_images
WHERE game_id = $1
ORDER BY position, id;

-- name: ListGamePlatforms :many
SELECT p.name
FROM platforms p
JOIN game_platforms gp ON gp.platform_id = p.id
WHERE gp.game_id = $1
ORDER BY p.name;

-- name: ListGameMechanics :many
SELECT
    t.id,
    t.name,
    coalesce(max(gtv.value) FILTER (WHERE gtv.identity_id = sqlc.arg(identity_id)), 0)::smallint AS current_vote
FROM tags t
JOIN game_tags gt ON gt.tag_id = t.id
LEFT JOIN game_tag_votes gtv ON gtv.game_id = gt.game_id AND gtv.tag_id = gt.tag_id
WHERE gt.game_id = sqlc.arg(game_id)
GROUP BY t.id, t.name
ORDER BY t.name;

-- name: SetGameMechanicVote :one
WITH locked_tag AS MATERIALIZED (
    SELECT gt.game_id, gt.tag_id, t.name, lower(replace(t.name, '-', ' ')) AS normalized_name
    FROM game_tags gt
    JOIN tags t ON t.id = gt.tag_id
    WHERE gt.game_id = sqlc.arg(game_id) AND gt.tag_id = sqlc.arg(tag_id)
    FOR UPDATE OF gt
), target AS MATERIALIZED (
    SELECT
        locked_tag.game_id,
        locked_tag.tag_id,
        locked_tag.name,
        locked_tag.normalized_name,
        coalesce(max(gtv.value) FILTER (WHERE gtv.identity_id = sqlc.arg(identity_id)), 0)::smallint AS old_vote,
        count(gtv.identity_id) FILTER (WHERE gtv.value = 1)::bigint AS approvals,
        count(gtv.identity_id) FILTER (WHERE gtv.value = -1)::bigint AS oppositions
    FROM locked_tag
    LEFT JOIN game_tag_votes gtv ON gtv.game_id = locked_tag.game_id AND gtv.tag_id = locked_tag.tag_id
    GROUP BY locked_tag.game_id, locked_tag.tag_id, locked_tag.name, locked_tag.normalized_name
), removed_vote AS (
    DELETE FROM game_tag_votes gtv
    USING target
    WHERE gtv.game_id = target.game_id AND gtv.tag_id = target.tag_id AND gtv.identity_id = sqlc.arg(identity_id)
      AND target.old_vote IS DISTINCT FROM sqlc.arg(vote)::smallint
    RETURNING gtv.identity_id
), saved_vote AS (
    INSERT INTO game_tag_votes (game_id, tag_id, identity_id, value, country_code)
    SELECT target.game_id, target.tag_id, sqlc.arg(identity_id), sqlc.arg(vote)::smallint, NULLIF(sqlc.arg(country_code)::text, '')
    FROM target, (SELECT count(*) FROM removed_vote) dependency
    WHERE sqlc.arg(vote)::smallint <> 0
      AND target.old_vote IS DISTINCT FROM sqlc.arg(vote)::smallint
      AND NOT (
        target.oppositions - CASE WHEN target.old_vote = -1 THEN 1 ELSE 0 END + CASE WHEN sqlc.arg(vote)::smallint = -1 THEN 1 ELSE 0 END
        > target.approvals - CASE WHEN target.old_vote = 1 THEN 1 ELSE 0 END + CASE WHEN sqlc.arg(vote)::smallint = 1 THEN 1 ELSE 0 END
      )
    ON CONFLICT (game_id, tag_id, identity_id)
    DO UPDATE SET value = EXCLUDED.value, country_code = EXCLUDED.country_code, updated_at = now()
    RETURNING identity_id
), decision AS MATERIALIZED (
    SELECT
        target.*,
        (target.approvals - CASE WHEN target.old_vote = 1 THEN 1 ELSE 0 END + CASE WHEN sqlc.arg(vote)::smallint = 1 THEN 1 ELSE 0 END)::bigint AS new_approvals,
        (target.oppositions - CASE WHEN target.old_vote = -1 THEN 1 ELSE 0 END + CASE WHEN sqlc.arg(vote)::smallint = -1 THEN 1 ELSE 0 END)::bigint AS new_oppositions
    FROM target, (SELECT count(*) FROM saved_vote) dependency
), recorded_event AS (
    INSERT INTO game_tag_vote_events (game_id, tag_id, identity_id, vote, country_code)
    SELECT decision.game_id, decision.tag_id, sqlc.arg(identity_id), sqlc.arg(vote)::smallint,
           NULLIF(sqlc.arg(country_code)::text, '')
    FROM decision
    WHERE decision.old_vote IS DISTINCT FROM sqlc.arg(vote)::smallint
    RETURNING id
), updated_proposal AS (
    UPDATE tag_proposals tp
    SET status = 'rejected', updated_at = now()
    FROM decision
    WHERE decision.new_oppositions > decision.new_approvals
      AND tp.game_id = decision.game_id
      AND tp.normalized_name = decision.normalized_name
      AND tp.status = 'applied'
    RETURNING tp.id
), removed_tag AS (
    DELETE FROM game_tags gt
    USING decision, (SELECT count(*) FROM updated_proposal) dependency
    WHERE decision.new_oppositions > decision.new_approvals
      AND gt.game_id = decision.game_id AND gt.tag_id = decision.tag_id
    RETURNING gt.tag_id
)
SELECT
    decision.tag_id AS id,
    decision.name,
    sqlc.arg(vote)::smallint AS current_vote,
    CASE WHEN EXISTS (SELECT 1 FROM removed_tag) THEN 'removed' ELSE 'confirmed' END::text AS status
FROM decision;
