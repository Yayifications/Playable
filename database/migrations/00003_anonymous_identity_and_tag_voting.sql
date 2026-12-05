-- +goose Up
CREATE TABLE participation_identities (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_seen_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO participation_identities (id)
SELECT id FROM users
ON CONFLICT (id) DO NOTHING;

ALTER TABLE game_recommendations
    ADD COLUMN identity_id UUID REFERENCES participation_identities(id) ON DELETE CASCADE;
UPDATE game_recommendations SET identity_id = user_id;
ALTER TABLE game_recommendations ALTER COLUMN identity_id SET NOT NULL;
ALTER TABLE game_recommendations DROP CONSTRAINT game_recommendations_pkey;
ALTER TABLE game_recommendations ALTER COLUMN user_id DROP NOT NULL;
ALTER TABLE game_recommendations ADD PRIMARY KEY (identity_id, game_id);

ALTER TABLE tag_proposals
    ADD COLUMN created_by_identity_id UUID REFERENCES participation_identities(id) ON DELETE CASCADE;
UPDATE tag_proposals SET created_by_identity_id = created_by;
ALTER TABLE tag_proposals ALTER COLUMN created_by_identity_id SET NOT NULL;
ALTER TABLE tag_proposals ALTER COLUMN created_by DROP NOT NULL;
ALTER TABLE tag_proposals DROP CONSTRAINT tag_proposals_status_check;
ALTER TABLE tag_proposals
    ADD CONSTRAINT tag_proposals_status_check
    CHECK (status IN ('pending', 'applied', 'rejected', 'hidden'));

ALTER TABLE tag_proposal_supports RENAME TO tag_proposal_votes;
ALTER TABLE tag_proposal_votes RENAME COLUMN user_id TO identity_id;
ALTER TABLE tag_proposal_votes
    ADD COLUMN value SMALLINT NOT NULL DEFAULT 1 CHECK (value IN (-1, 1));
ALTER TABLE tag_proposal_votes
    DROP CONSTRAINT tag_proposal_supports_user_id_fkey;
ALTER TABLE tag_proposal_votes
    ADD CONSTRAINT tag_proposal_votes_identity_id_fkey
    FOREIGN KEY (identity_id) REFERENCES participation_identities(id) ON DELETE CASCADE;

CREATE TABLE tag_proposal_reports (
    proposal_id UUID NOT NULL REFERENCES tag_proposals(id) ON DELETE CASCADE,
    identity_id UUID NOT NULL REFERENCES participation_identities(id) ON DELETE CASCADE,
    reason TEXT NOT NULL CHECK (reason IN ('spoiler', 'inappropriate')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (proposal_id, identity_id)
);

CREATE INDEX tag_proposal_votes_identity_idx ON tag_proposal_votes (identity_id, created_at DESC);
CREATE INDEX tag_proposal_reports_proposal_idx ON tag_proposal_reports (proposal_id);

-- +goose StatementBegin
CREATE FUNCTION set_tag_proposal_vote(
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

-- +goose StatementBegin
CREATE FUNCTION report_tag_proposal(
    p_proposal_id UUID,
    p_game_id UUID,
    p_identity_id UUID,
    p_reason TEXT,
    p_report_threshold BIGINT
) RETURNS TABLE (status TEXT, report_count BIGINT)
LANGUAGE plpgsql AS $$
DECLARE
    total BIGINT;
    new_status TEXT;
BEGIN
    PERFORM 1 FROM tag_proposals tp
    WHERE tp.id = p_proposal_id AND tp.game_id = p_game_id AND tp.status = 'pending'
    FOR UPDATE;

    IF NOT FOUND THEN
        RETURN;
    END IF;

    INSERT INTO tag_proposal_reports (proposal_id, identity_id, reason)
    VALUES (p_proposal_id, p_identity_id, p_reason)
    ON CONFLICT (proposal_id, identity_id) DO NOTHING;

    SELECT count(*)::bigint INTO total
    FROM tag_proposal_reports tpr
    WHERE tpr.proposal_id = p_proposal_id;

    new_status := CASE WHEN total >= p_report_threshold THEN 'hidden' ELSE 'pending' END;
    UPDATE tag_proposals tp SET status = new_status, updated_at = now()
    WHERE tp.id = p_proposal_id;

    RETURN QUERY SELECT new_status, total;
END;
$$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION IF EXISTS report_tag_proposal(UUID, UUID, UUID, TEXT, BIGINT);
DROP FUNCTION IF EXISTS set_tag_proposal_vote(UUID, UUID, UUID, SMALLINT, BIGINT, BIGINT);
DROP TABLE IF EXISTS tag_proposal_reports;
DROP INDEX IF EXISTS tag_proposal_votes_identity_idx;

ALTER TABLE tag_proposal_votes DROP CONSTRAINT tag_proposal_votes_identity_id_fkey;
ALTER TABLE tag_proposal_votes DROP COLUMN value;
ALTER TABLE tag_proposal_votes RENAME COLUMN identity_id TO user_id;
ALTER TABLE tag_proposal_votes RENAME TO tag_proposal_supports;
ALTER TABLE tag_proposal_supports
    ADD CONSTRAINT tag_proposal_supports_user_id_fkey
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;

ALTER TABLE tag_proposals DROP CONSTRAINT tag_proposals_status_check;
UPDATE tag_proposals SET status = 'rejected' WHERE status = 'hidden';
ALTER TABLE tag_proposals
    ADD CONSTRAINT tag_proposals_status_check
    CHECK (status IN ('pending', 'applied', 'rejected'));
ALTER TABLE tag_proposals DROP COLUMN created_by_identity_id;
ALTER TABLE tag_proposals ALTER COLUMN created_by SET NOT NULL;

ALTER TABLE game_recommendations DROP CONSTRAINT game_recommendations_pkey;
ALTER TABLE game_recommendations DROP COLUMN identity_id;
ALTER TABLE game_recommendations ALTER COLUMN user_id SET NOT NULL;
ALTER TABLE game_recommendations ADD PRIMARY KEY (user_id, game_id);

DROP TABLE IF EXISTS participation_identities;
