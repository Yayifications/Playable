-- +goose Up
CREATE EXTENSION IF NOT EXISTS pg_trgm;

ALTER TABLE games
    ADD COLUMN catalog_status TEXT NOT NULL DEFAULT 'published'
        CHECK (catalog_status IN ('draft', 'published'));

CREATE TABLE game_sources (
    provider TEXT NOT NULL,
    external_id TEXT NOT NULL,
    game_id UUID NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    source_url TEXT,
    checksum TEXT,
    retrieved_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    raw_payload JSONB,
    PRIMARY KEY (provider, external_id),
    UNIQUE (provider, game_id)
);

CREATE TABLE game_aliases (
    game_id UUID NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    PRIMARY KEY (game_id, name)
);

ALTER TABLE game_images
    ADD COLUMN provider TEXT,
    ADD COLUMN external_id TEXT,
    ADD COLUMN source_url TEXT;

ALTER TABLE platforms
    ADD COLUMN igdb_id BIGINT UNIQUE;

CREATE TABLE catalog_import_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider TEXT NOT NULL,
    kind TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('running', 'completed', 'failed')),
    requested_count INTEGER NOT NULL CHECK (requested_count > 0),
    imported_count INTEGER NOT NULL DEFAULT 0,
    skipped_count INTEGER NOT NULL DEFAULT 0,
    error_message TEXT,
    started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX catalog_import_jobs_one_initial_running_idx
    ON catalog_import_jobs (provider, kind)
    WHERE status = 'running' AND kind = 'initial';

CREATE INDEX games_name_trgm_idx ON games USING gin (name gin_trgm_ops);
CREATE INDEX game_aliases_name_trgm_idx ON game_aliases USING gin (name gin_trgm_ops);
CREATE INDEX games_published_name_idx ON games (name) WHERE catalog_status = 'published';

-- +goose Down
DROP INDEX IF EXISTS games_published_name_idx;
DROP INDEX IF EXISTS game_aliases_name_trgm_idx;
DROP INDEX IF EXISTS games_name_trgm_idx;
DROP INDEX IF EXISTS catalog_import_jobs_one_initial_running_idx;
DROP TABLE IF EXISTS catalog_import_jobs;
ALTER TABLE platforms DROP COLUMN IF EXISTS igdb_id;
ALTER TABLE game_images
    DROP COLUMN IF EXISTS source_url,
    DROP COLUMN IF EXISTS external_id,
    DROP COLUMN IF EXISTS provider;
DROP TABLE IF EXISTS game_aliases;
DROP TABLE IF EXISTS game_sources;
ALTER TABLE games DROP COLUMN IF EXISTS catalog_status;
