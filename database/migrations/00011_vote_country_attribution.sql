-- +goose Up
ALTER TABLE game_recommendations ADD COLUMN country_code TEXT
    CHECK (country_code IS NULL OR country_code ~ '^[A-Z]{2}$');
ALTER TABLE game_recommendation_events ADD COLUMN country_code TEXT
    CHECK (country_code IS NULL OR country_code ~ '^[A-Z]{2}$');
ALTER TABLE tag_proposal_votes ADD COLUMN country_code TEXT
    CHECK (country_code IS NULL OR country_code ~ '^[A-Z]{2}$');
ALTER TABLE game_tag_votes ADD COLUMN country_code TEXT
    CHECK (country_code IS NULL OR country_code ~ '^[A-Z]{2}$');

CREATE TABLE tag_proposal_vote_events (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    proposal_id UUID NOT NULL,
    game_id UUID NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    tag_name TEXT NOT NULL,
    identity_id UUID NOT NULL REFERENCES participation_identities(id) ON DELETE CASCADE,
    vote SMALLINT NOT NULL CHECK (vote IN (-1, 0, 1)),
    country_code TEXT CHECK (country_code IS NULL OR country_code ~ '^[A-Z]{2}$'),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE game_tag_vote_events (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    game_id UUID NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    tag_id UUID NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    identity_id UUID NOT NULL REFERENCES participation_identities(id) ON DELETE CASCADE,
    vote SMALLINT NOT NULL CHECK (vote IN (-1, 0, 1)),
    country_code TEXT CHECK (country_code IS NULL OR country_code ~ '^[A-Z]{2}$'),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX game_recommendations_country_game_idx ON game_recommendations (country_code, game_id, recommendation);
CREATE INDEX game_recommendation_events_country_created_idx ON game_recommendation_events (country_code, created_at DESC);
CREATE INDEX tag_proposal_votes_country_proposal_idx ON tag_proposal_votes (country_code, proposal_id, value);
CREATE INDEX game_tag_votes_country_game_idx ON game_tag_votes (country_code, game_id, tag_id, value);
CREATE INDEX tag_proposal_vote_events_country_game_idx ON tag_proposal_vote_events (country_code, game_id, created_at DESC);
CREATE INDEX game_tag_vote_events_country_game_idx ON game_tag_vote_events (country_code, game_id, created_at DESC);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION record_game_recommendation_event() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'INSERT' OR OLD.recommendation IS DISTINCT FROM NEW.recommendation THEN
        INSERT INTO game_recommendation_events (game_id, identity_id, recommendation, country_code)
        VALUES (NEW.game_id, NEW.identity_id, NEW.recommendation, NEW.country_code);
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP FUNCTION IF EXISTS set_tag_proposal_vote(UUID, UUID, UUID, SMALLINT, BIGINT);

-- +goose StatementBegin
CREATE FUNCTION set_tag_proposal_vote(
    p_proposal_id UUID,
    p_game_id UUID,
    p_identity_id UUID,
    p_vote SMALLINT,
    p_approval_margin BIGINT,
    p_country_code TEXT
) RETURNS TABLE (
    id UUID, name TEXT, score BIGINT, current_vote SMALLINT,
    reported_by_current_identity BOOLEAN, status TEXT
) LANGUAGE plpgsql AS $$
DECLARE
    proposal_name TEXT;
    proposal_normalized_name TEXT;
    old_vote SMALLINT := 0;
    approvals BIGINT;
    oppositions BIGINT;
    new_score BIGINT;
    new_status TEXT := 'pending';
    applied_tag_id UUID;
BEGIN
    SELECT tp.name, tp.normalized_name INTO proposal_name, proposal_normalized_name
    FROM tag_proposals tp
    WHERE tp.id = p_proposal_id AND tp.game_id = p_game_id AND tp.status = 'pending'
    FOR UPDATE;
    IF NOT FOUND THEN RETURN; END IF;

    SELECT tpv.value INTO old_vote FROM tag_proposal_votes tpv
    WHERE tpv.proposal_id = p_proposal_id AND tpv.identity_id = p_identity_id;
    old_vote := coalesce(old_vote, 0);

    IF old_vote IS DISTINCT FROM p_vote THEN
        DELETE FROM tag_proposal_votes
        WHERE proposal_id = p_proposal_id AND identity_id = p_identity_id;
        IF p_vote <> 0 THEN
            INSERT INTO tag_proposal_votes (proposal_id, identity_id, value, country_code)
            VALUES (p_proposal_id, p_identity_id, p_vote, p_country_code);
        END IF;
        INSERT INTO tag_proposal_vote_events
            (proposal_id, game_id, tag_name, identity_id, vote, country_code)
        VALUES (p_proposal_id, p_game_id, proposal_name, p_identity_id, p_vote, p_country_code);
    END IF;

    SELECT count(*) FILTER (WHERE value = 1)::bigint,
           count(*) FILTER (WHERE value = -1)::bigint
    INTO approvals, oppositions
    FROM tag_proposal_votes WHERE proposal_id = p_proposal_id;
    new_score := approvals - oppositions;

    IF oppositions > approvals THEN
        new_status := 'rejected';
    ELSIF new_score > p_approval_margin THEN
        new_status := 'applied';
        SELECT t.id INTO applied_tag_id FROM tags t
        WHERE lower(replace(t.name, '-', ' ')) = proposal_normalized_name LIMIT 1;
        IF applied_tag_id IS NULL THEN
            INSERT INTO tags (name) VALUES (proposal_name)
            ON CONFLICT ON CONSTRAINT tags_name_key DO UPDATE SET name = EXCLUDED.name
            RETURNING tags.id INTO applied_tag_id;
        END IF;
        INSERT INTO game_tags (game_id, tag_id) VALUES (p_game_id, applied_tag_id)
        ON CONFLICT DO NOTHING;
        INSERT INTO game_tag_votes (game_id, tag_id, identity_id, value, country_code, created_at, updated_at)
        SELECT p_game_id, applied_tag_id, identity_id, value, country_code, created_at, created_at
        FROM tag_proposal_votes WHERE proposal_id = p_proposal_id
        ON CONFLICT (game_id, tag_id, identity_id) DO UPDATE
        SET value = EXCLUDED.value, country_code = EXCLUDED.country_code, updated_at = now();
    END IF;

    UPDATE tag_proposals SET status = new_status, updated_at = now()
    WHERE tag_proposals.id = p_proposal_id;
    RETURN QUERY SELECT p_proposal_id, proposal_name, new_score, p_vote,
        EXISTS (SELECT 1 FROM tag_proposal_reports
                WHERE proposal_id = p_proposal_id AND identity_id = p_identity_id),
        new_status;
END;
$$;
-- +goose StatementEnd

-- Existing records intentionally remain NULL because their interaction country is unknowable.

-- +goose Down
DROP FUNCTION IF EXISTS set_tag_proposal_vote(UUID, UUID, UUID, SMALLINT, BIGINT, TEXT);
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION record_game_recommendation_event() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'INSERT' OR OLD.recommendation IS DISTINCT FROM NEW.recommendation THEN
        INSERT INTO game_recommendation_events (game_id, identity_id, recommendation)
        VALUES (NEW.game_id, NEW.identity_id, NEW.recommendation);
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
DROP INDEX IF EXISTS game_tag_vote_events_country_game_idx;
DROP INDEX IF EXISTS tag_proposal_vote_events_country_game_idx;
DROP INDEX IF EXISTS game_recommendation_events_country_created_idx;
DROP INDEX IF EXISTS tag_proposal_votes_country_proposal_idx;
DROP INDEX IF EXISTS game_tag_votes_country_game_idx;
DROP INDEX IF EXISTS game_recommendations_country_game_idx;
DROP TABLE IF EXISTS game_tag_vote_events;
DROP TABLE IF EXISTS tag_proposal_vote_events;
ALTER TABLE game_tag_votes DROP COLUMN country_code;
ALTER TABLE tag_proposal_votes DROP COLUMN country_code;
ALTER TABLE game_recommendation_events DROP COLUMN country_code;
ALTER TABLE game_recommendations DROP COLUMN country_code;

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

    SELECT count(*) FILTER (WHERE value = 1)::bigint,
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

    UPDATE tag_proposals SET status = new_status, updated_at = now()
    WHERE tag_proposals.id = p_proposal_id;

    RETURN QUERY SELECT p_proposal_id, proposal_name, new_score, p_vote,
        EXISTS (SELECT 1 FROM tag_proposal_reports
                WHERE proposal_id = p_proposal_id AND identity_id = p_identity_id),
        new_status;
END;
$$;
-- +goose StatementEnd
