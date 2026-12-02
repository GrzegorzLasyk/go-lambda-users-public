package terraform

import (
	"context"
	"errors"
	"log"

	"github.com/GrzegorzLasyk/go-lambda-users/internal/dbadmin/ports/inbound"
)

// Event is the Terraform-specific invocation contract. No passwords are passed
// through the event: only references to Secrets Manager secrets.
type Event struct {
	Operation       string `json:"operation"`
	DatabaseHost    string `json:"database_host"`
	DatabasePort    uint16 `json:"database_port"`
	DatabaseName    string `json:"database_name"`
	MasterSecretARN string `json:"master_secret_arn"`
	AppSecretARN    string `json:"app_secret_arn"`
}

// Result intentionally carries no secrets or database connection details.
type Result struct {
	Status string `json:"status"`
}

type Handler struct {
	useCase inbound.InitializeDatabase
}

func NewHandler(useCase inbound.InitializeDatabase) (*Handler, error) {
	if useCase == nil {
		return nil, errors.New("initialize database use case is required")
	}
	return &Handler{useCase: useCase}, nil
}

// Handle runs the existing hexagonal use case. Unlike a CloudFormation custom
// resource, Terraform expects the Lambda invocation itself to return a result.
// It has no CloudFormation ResponseURL and never implements a delete operation.
func (h *Handler) Handle(ctx context.Context, event Event) (Result, error) {
	if h == nil || h.useCase == nil {
		return Result{}, errors.New("Terraform handler is not configured")
	}

	if event.Operation != "initialize" {
		return Result{}, errors.New("unsupported Terraform database operation")
	}

	request := inbound.InitializeDatabaseRequest{
		DatabaseHost:    event.DatabaseHost,
		DatabasePort:    event.DatabasePort,
		DatabaseName:    event.DatabaseName,
		MasterSecretARN: event.MasterSecretARN,
		AppSecretARN:    event.AppSecretARN,
	}

	if err := h.useCase.Initialize(ctx, request); err != nil {
		// Raw PostgreSQL/SDK errors can contain SQL or connection details.
		// Do not propagate them in the Lambda response or Terraform state.
		log.Printf("ERROR Terraform database initialization failed: %s", safeDiagnostic(err))
		return Result{}, errors.New("database initialization failed")
	}

	log.Print("INFO Terraform database initialization completed")
	return Result{Status: "SUCCESS"}, nil
}
