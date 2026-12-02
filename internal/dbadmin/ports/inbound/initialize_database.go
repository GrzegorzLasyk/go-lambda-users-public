package inbound

import "context"

// InitializeDatabaseRequest contains the information required
// to initialize or update the PostgreSQL database.
type InitializeDatabaseRequest struct {
	DatabaseHost    string
	DatabasePort    uint16
	DatabaseName    string
	MasterSecretARN string
	AppSecretARN    string
}

// InitializeDatabase defines the operations exposed by
// the database administration application.
type InitializeDatabase interface {
	Initialize(
		ctx context.Context,
		request InitializeDatabaseRequest,
	) error
}
