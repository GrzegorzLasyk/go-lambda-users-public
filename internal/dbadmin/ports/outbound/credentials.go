package outbound

import "context"

// Credentials represents PostgreSQL authentication data.
// Passwords must never be written to application logs.
type Credentials struct {
	Username string
	Password string
}

// CredentialsProvider retrieves database credentials
// from an external secrets storage system.
type CredentialsProvider interface {
	GetCredentials(
		ctx context.Context,
		secretARN string,
	) (Credentials, error)
}
