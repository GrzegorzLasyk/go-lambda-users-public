package application

import (
	"context"
	"errors"

	"github.com/GrzegorzLasyk/go-lambda-users/internal/dbadmin/ports/inbound"
	"github.com/GrzegorzLasyk/go-lambda-users/internal/dbadmin/ports/outbound"
)

// InitializeDatabase coordinates PostgreSQL initialization.
type InitializeDatabase struct {
	credentials outbound.CredentialsProvider
	bootstrap   outbound.RoleBootstrapper
	migrations  outbound.MigrationRunner
}

// NewInitializeDatabase creates the application use case.
func NewInitializeDatabase(
	credentials outbound.CredentialsProvider,
	bootstrap outbound.RoleBootstrapper,
	migrations outbound.MigrationRunner,
) *InitializeDatabase {
	return &InitializeDatabase{
		credentials: credentials,
		bootstrap:   bootstrap,
		migrations:  migrations,
	}
}

// Compile-time check that the use case implements
// the inbound port.
var _ inbound.InitializeDatabase = (*InitializeDatabase)(nil)

// Initialize prepares database roles and applies migrations.
//
// Both operations must be idempotent because CloudFormation
// may invoke a Custom Resource more than once.
func (uc *InitializeDatabase) Initialize(
	ctx context.Context,
	request inbound.InitializeDatabaseRequest,
) error {
	if err := validateRequest(request); err != nil {
		return err
	}

	if uc.credentials == nil ||
		uc.bootstrap == nil ||
		uc.migrations == nil {
		return errors.New("database administration dependencies are not configured")
	}

	connection := outbound.DatabaseConnection{
		Host: request.DatabaseHost,
		Port: request.DatabasePort,
		Name: request.DatabaseName,
	}

	master, err := uc.credentials.GetCredentials(
		ctx,
		request.MasterSecretARN,
	)
	if err != nil {
		return &StageError{Stage: "read_master_secret", Err: err}
	}

	app, err := uc.credentials.GetCredentials(
		ctx,
		request.AppSecretARN,
	)
	if err != nil {
		return &StageError{Stage: "read_application_secret", Err: err}
	}

	if err := uc.bootstrap.Bootstrap(
		ctx,
		connection,
		master,
		app,
	); err != nil {
		return &StageError{Stage: "bootstrap_roles", Err: err}
	}

	if err := uc.migrations.Apply(
		ctx,
		connection,
		master,
	); err != nil {
		return &StageError{Stage: "apply_migrations", Err: err}
	}

	return nil
}

func validateRequest(
	request inbound.InitializeDatabaseRequest,
) error {
	if request.DatabaseHost == "" {
		return errors.New("database host is required")
	}

	if request.DatabasePort == 0 {
		return errors.New("database port is required")
	}

	if request.DatabaseName == "" {
		return errors.New("database name is required")
	}

	if request.MasterSecretARN == "" {
		return errors.New("master secret ARN is required")
	}

	if request.AppSecretARN == "" {
		return errors.New("application secret ARN is required")
	}

	return nil
}
