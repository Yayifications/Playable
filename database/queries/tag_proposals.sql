-- name: ListGameTagProposals :many
SELECT
    tp.id,
    tp.name,
    coalesce(sum(tpv.value), 0)::bigint AS score,
    coalesce(max(tpv.value) FILTER (WHERE tpv.identity_id = sqlc.arg(identity_id)), 0)::smallint AS current_vote,
    EXISTS (
        SELECT 1 FROM tag_proposal_reports tpr
        WHERE tpr.proposal_id = tp.id AND tpr.identity_id = sqlc.arg(identity_id)
    )::boolean AS reported_by_current_identity
FROM tag_proposals tp
LEFT JOIN tag_proposal_votes tpv ON tpv.proposal_id = tp.id
WHERE tp.game_id = sqlc.arg(game_id) AND tp.status = 'pending'
GROUP BY tp.id, tp.name, tp.updated_at
ORDER BY tp.updated_at DESC, tp.name;

-- name: DeleteStaleTagProposals :exec
DELETE FROM tag_proposals tp
WHERE tp.game_id = sqlc.arg(game_id)
  AND tp.status = 'pending'
  AND (
    tp.created_at <= now() - interval '14 days'
    OR (SELECT count(*) FROM tag_proposal_votes WHERE proposal_id = tp.id AND value = -1)
       > (SELECT count(*) FROM tag_proposal_votes WHERE proposal_id = tp.id AND value = 1)
  );

-- name: GameHasConfirmedTag :one
SELECT EXISTS (
    SELECT 1
    FROM game_tags gt
    JOIN tags t ON t.id = gt.tag_id
    WHERE gt.game_id = $1 AND lower(replace(t.name, '-', ' ')) = $2
);

-- name: UpsertTagProposalVote :one
WITH proposal AS (
    INSERT INTO tag_proposals (game_id, name, normalized_name, created_by_identity_id)
    VALUES (sqlc.arg(game_id), sqlc.arg(name), sqlc.arg(normalized_name), sqlc.arg(identity_id))
    ON CONFLICT (game_id, normalized_name) WHERE status = 'pending'
    DO UPDATE SET updated_at = now()
    RETURNING id, name
), vote AS (
    INSERT INTO tag_proposal_votes (proposal_id, identity_id, value, country_code)
    SELECT id, sqlc.arg(identity_id), 1, NULLIF(sqlc.arg(country_code)::text, '') FROM proposal
    ON CONFLICT (proposal_id, identity_id) DO UPDATE
    SET value = 1, country_code = EXCLUDED.country_code
    WHERE tag_proposal_votes.value IS DISTINCT FROM 1
    RETURNING proposal_id
), event AS (
    INSERT INTO tag_proposal_vote_events (proposal_id, game_id, tag_name, identity_id, vote, country_code)
    SELECT proposal.id, sqlc.arg(game_id), proposal.name, sqlc.arg(identity_id), 1, NULLIF(sqlc.arg(country_code)::text, '')
    FROM proposal JOIN vote ON vote.proposal_id = proposal.id
    RETURNING id
)
SELECT
    proposal.id,
    proposal.name,
    (SELECT coalesce(sum(value), 0)::bigint FROM tag_proposal_votes WHERE proposal_id = proposal.id) AS score,
    1::smallint AS current_vote,
    false::boolean AS reported_by_current_identity,
    'pending'::text AS status
FROM proposal;

-- name: SetTagProposalVote :one
SELECT count(*)::bigint AS affected
FROM set_tag_proposal_vote(
    sqlc.arg(proposal_id),
    sqlc.arg(game_id),
    sqlc.arg(identity_id),
    sqlc.arg(vote)::smallint,
    sqlc.arg(approval_margin),
    NULLIF(sqlc.arg(country_code)::text, '')
);

-- name: GetTagProposalState :one
SELECT
    tp.id,
    tp.name,
    coalesce(sum(tpv.value), 0)::bigint AS score,
    coalesce(max(tpv.value) FILTER (WHERE tpv.identity_id = sqlc.arg(identity_id)), 0)::smallint AS current_vote,
    EXISTS (
        SELECT 1 FROM tag_proposal_reports tpr
        WHERE tpr.proposal_id = tp.id AND tpr.identity_id = sqlc.arg(identity_id)
    )::boolean AS reported_by_current_identity,
    tp.status
FROM tag_proposals tp
LEFT JOIN tag_proposal_votes tpv ON tpv.proposal_id = tp.id
WHERE tp.id = sqlc.arg(proposal_id) AND tp.game_id = sqlc.arg(game_id)
GROUP BY tp.id, tp.name, tp.status;

-- name: ReportTagProposal :one
SELECT count(*)::bigint AS affected
FROM report_tag_proposal(
    sqlc.arg(proposal_id),
    sqlc.arg(game_id),
    sqlc.arg(identity_id),
    sqlc.arg(reason),
    sqlc.arg(report_threshold)
);

-- name: TouchParticipationIdentity :exec
INSERT INTO participation_identities (id)
VALUES ($1)
ON CONFLICT (id) DO UPDATE SET last_seen_at = now();
