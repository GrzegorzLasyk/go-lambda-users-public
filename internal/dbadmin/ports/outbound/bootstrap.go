package outbound

import "context"

// RoleBootstrapper prepares application database roles
// and grants the required PostgreSQL permissions.
//
// Implementations must be safe to execute more than once.
type RoleBootstrapper interface {
	Bootstrap(
		ctx context.Context,
		connection DatabaseConnection,
		masterCredentials Credentials,
		appCredentials Credentials,
	) error
}
