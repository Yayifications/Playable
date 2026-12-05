-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION set_tag_proposal_vote(
    p_proposal_id UUID,
    p_game_id UUID,
    p_identity_id UUID,
    p_vote SMALLINT,
    p_approval_threshold BIGINT,
    p_rejection_threshold BIGINT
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
    old_score BIGINT;
    old_vote SMALLINT;
    new_score BIGINT;
    new_status TEXT := 'pending';
    applied_tag_id UUID;
BEGIN
    SELECT tp.name, tp.normalized_name
    INTO proposal_name, proposal_normalized_name
    FROM tag_proposals tp
    WHERE tp.id = p_proposal_id AND tp.game_id = p_game_id AND tp.status = 'pending'
    FOR UPDATE;

    IF NOT FOUND THEN
        RETURN;
    END IF;

    SELECT
        coalesce(sum(tpv.value), 0)::bigint,
        coalesce(max(tpv.value) FILTER (WHERE tpv.identity_id = p_identity_id), 0)::smallint
    INTO old_score, old_vote
    FROM tag_proposal_votes tpv
    WHERE tpv.proposal_id = p_proposal_id;

    DELETE FROM tag_proposal_votes tpv
    WHERE tpv.proposal_id = p_proposal_id AND tpv.identity_id = p_identity_id;

    IF p_vote <> 0 THEN
        INSERT INTO tag_proposal_votes (proposal_id, identity_id, value)
        VALUES (p_proposal_id, p_identity_id, p_vote);
    END IF;

    new_score := old_score - old_vote + p_vote;

    IF new_score >= p_approval_threshold THEN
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
    ELSIF new_score <= p_rejection_threshold THEN
        new_status := 'rejected';
    END IF;

    UPDATE tag_proposals tp
    SET status = new_status, updated_at = now()
    WHERE tp.id = p_proposal_id;

    RETURN QUERY SELECT
        p_proposal_id,
        proposal_name,
        new_score,
        p_vote,
        EXISTS (
            SELECT 1 FROM tag_proposal_reports tpr
            WHERE tpr.proposal_id = p_proposal_id AND tpr.identity_id = p_identity_id
        ),
        new_status;
END;
$$;
-- +goose StatementEnd

-- +goose Down
-- No safe down migration: restoring the ambiguous function would reintroduce a production error.
SELECT 1;
