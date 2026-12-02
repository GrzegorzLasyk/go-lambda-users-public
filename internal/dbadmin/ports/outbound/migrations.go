package outbound

import "context"

// DatabaseConnection contains non-sensitive connection
// configuration for PostgreSQL.
type DatabaseConnection struct {
	Host string
	Port uint16
	Name string
}

// MigrationRunner applies pending database schema migrations.
// Implementations must track applied versions and prevent
// duplicate execution.
type MigrationRunner interface {
	Apply(
		ctx context.Context,
		connection DatabaseConnection,
		credentials Credentials,
	) error
}
