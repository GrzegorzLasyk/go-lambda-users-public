package schema

import "embed"

// Files contains versioned PostgreSQL migration scripts.
//
//go:embed *.sql
var Files embed.FS
