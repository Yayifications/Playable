package seeds

import "embed"

// Files contains development-only seed data.
//
//go:embed *.sql
var Files embed.FS
