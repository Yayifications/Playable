-- +goose Up
CREATE TABLE game_recommendation_events (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    game_id UUID NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    identity_id UUID NOT NULL REFERENCES participation_identities(id) ON DELETE CASCADE,
    recommendation TEXT NOT NULL CHECK (recommendation IN ('playable', 'unplayable')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX game_recommendation_events_game_created_idx
    ON game_recommendation_events (game_id, created_at DESC);
CREATE INDEX game_recommendation_events_created_idx
    ON game_recommendation_events (created_at DESC);

-- Historical changes cannot be reconstructed. Seed one event from each current
-- recommendation so existing participation has a last-known activity point.
INSERT INTO game_recommendation_events (game_id, identity_id, recommendation, created_at)
SELECT game_id, identity_id, recommendation, updated_at
FROM game_recommendations;

-- +goose StatementBegin
CREATE FUNCTION record_game_recommendation_event() RETURNS trigger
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

CREATE TRIGGER game_recommendations_record_event
AFTER INSERT OR UPDATE OF recommendation ON game_recommendations
FOR EACH ROW EXECUTE FUNCTION record_game_recommendation_event();

-- +goose Down
DROP TRIGGER IF EXISTS game_recommendations_record_event ON game_recommendations;
DROP FUNCTION IF EXISTS record_game_recommendation_event();
DROP INDEX IF EXISTS game_recommendation_events_created_idx;
DROP INDEX IF EXISTS game_recommendation_events_game_created_idx;
DROP TABLE IF EXISTS game_recommendation_events;
