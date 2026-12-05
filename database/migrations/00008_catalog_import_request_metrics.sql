-- +goose Up
ALTER TABLE catalog_import_jobs
    ADD COLUMN updated_count INTEGER NOT NULL DEFAULT 0;

CREATE TABLE catalog_import_requests (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    job_id UUID NOT NULL REFERENCES catalog_import_jobs(id) ON DELETE CASCADE,
    request_number INTEGER NOT NULL CHECK (request_number > 0),
    endpoint TEXT NOT NULL,
    segment TEXT NOT NULL CHECK (segment IN ('popular', 'classic', 'recent')),
    page_offset INTEGER NOT NULL CHECK (page_offset >= 0),
    response_bytes BIGINT NOT NULL CHECK (response_bytes >= 0),
    received_count INTEGER NOT NULL CHECK (received_count >= 0),
    inserted_count INTEGER NOT NULL DEFAULT 0 CHECK (inserted_count >= 0),
    updated_count INTEGER NOT NULL DEFAULT 0 CHECK (updated_count >= 0),
    skipped_count INTEGER NOT NULL DEFAULT 0 CHECK (skipped_count >= 0),
    database_bytes_delta BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (job_id, request_number)
);

CREATE INDEX catalog_import_requests_job_idx
    ON catalog_import_requests (job_id, request_number);

-- +goose Down
DROP INDEX IF EXISTS catalog_import_requests_job_idx;
DROP TABLE IF EXISTS catalog_import_requests;
ALTER TABLE catalog_import_jobs DROP COLUMN IF EXISTS updated_count;
