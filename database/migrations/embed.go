package migrations

import "embed"

// Files contains the versioned database migrations used by Goose.
//
//go:embed *.sql
var Files embed.FS
