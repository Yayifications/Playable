-- +goose Up

-- Preserve votes from proposals that were already applied before continuous voting existed.
INSERT INTO game_tag_votes (game_id, tag_id, identity_id, value, created_at, updated_at)
SELECT tp.game_id, t.id, tpv.identity_id, tpv.value, tpv.created_at, tpv.created_at
FROM tag_proposals tp
JOIN tags t ON lower(replace(t.name, '-', ' ')) = tp.normalized_name
JOIN game_tags gt ON gt.game_id = tp.game_id AND gt.tag_id = t.id
JOIN tag_proposal_votes tpv ON tpv.proposal_id = tp.id
WHERE tp.status = 'applied'
ON CONFLICT (game_id, tag_id, identity_id) DO NOTHING;

DROP FUNCTION IF EXISTS set_tag_proposal_vote(UUID, UUID, UUID, SMALLINT, BIGINT, BIGINT);

-- +goose StatementBegin
CREATE FUNCTION set_tag_proposal_vote(
    p_proposal_id UUID,
    p_game_id UUID,
    p_identity_id UUID,
    p_vote SMALLINT,
    p_approval_margin BIGINT
) RETURNS TABLE (
    id UUID,
    name TEXT,
    score BIGINT,
    current_vote SMALLINT,
    reported_by_current_identity BOOLEAN,
    status TEXT
) LANGUAGE plpgsql AS $$
DECLARE
    proposal_name TEXT;
    proposal_normalized_name TEXT;
    approvals BIGINT;
    oppositions BIGINT;
    new_score BIGINT;
    new_status TEXT := 'pending';
    applied_tag_id UUID;
BEGIN
    SELECT tp.name, tp.normalized_name
    INTO proposal_name, proposal_normalized_name
    FROM tag_proposals tp
    WHERE tp.id = p_proposal_id AND tp.game_id = p_game_id AND tp.status = 'pending'
    FOR UPDATE;

    IF NOT FOUND THEN RETURN; END IF;

    DELETE FROM tag_proposal_votes
    WHERE proposal_id = p_proposal_id AND identity_id = p_identity_id;

    IF p_vote <> 0 THEN
        INSERT INTO tag_proposal_votes (proposal_id, identity_id, value)
        VALUES (p_proposal_id, p_identity_id, p_vote);
    END IF;

    SELECT
        count(*) FILTER (WHERE value = 1)::bigint,
        count(*) FILTER (WHERE value = -1)::bigint
    INTO approvals, oppositions
    FROM tag_proposal_votes
    WHERE proposal_id = p_proposal_id;

    new_score := approvals - oppositions;

    IF oppositions > approvals THEN
        new_status := 'rejected';
    ELSIF new_score > p_approval_margin THEN
        new_status := 'applied';

        SELECT t.id INTO applied_tag_id
        FROM tags t
        WHERE lower(replace(t.name, '-', ' ')) = proposal_normalized_name
        LIMIT 1;

        IF applied_tag_id IS NULL THEN
            INSERT INTO tags (name) VALUES (proposal_name)
            ON CONFLICT ON CONSTRAINT tags_name_key DO UPDATE SET name = EXCLUDED.name
            RETURNING tags.id INTO applied_tag_id;
        END IF;

        INSERT INTO game_tags (game_id, tag_id)
        VALUES (p_game_id, applied_tag_id)
        ON CONFLICT DO NOTHING;

        INSERT INTO game_tag_votes (game_id, tag_id, identity_id, value, created_at, updated_at)
        SELECT p_game_id, applied_tag_id, identity_id, value, created_at, created_at
        FROM tag_proposal_votes
        WHERE proposal_id = p_proposal_id
        ON CONFLICT (game_id, tag_id, identity_id)
        DO UPDATE SET value = EXCLUDED.value, updated_at = now();
    END IF;

    UPDATE tag_proposals
    SET status = new_status, updated_at = now()
    WHERE tag_proposals.id = p_proposal_id;

    RETURN QUERY SELECT
        p_proposal_id,
        proposal_name,
        new_score,
        p_vote,
        EXISTS (
            SELECT 1 FROM tag_proposal_reports
            WHERE proposal_id = p_proposal_id AND identity_id = p_identity_id
        ),
        new_status;
END;
$$;
-- +goose StatementEnd

-- +goose Down
-- The previous proposal-vote function is intentionally not restored.
SELECT 1;
