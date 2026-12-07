-- +goose Up
CREATE UNIQUE INDEX catalog_import_jobs_one_recent_sync_running_idx
    ON catalog_import_jobs (provider, kind)
    WHERE status = 'running' AND kind = 'recent_sync';

-- +goose Down
DROP INDEX IF EXISTS catalog_import_jobs_one_recent_sync_running_idx;
