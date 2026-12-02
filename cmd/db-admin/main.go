package main

import (
	"context"
	"log"
	"os"

	"github.com/aws/aws-lambda-go/lambda"

	"github.com/GrzegorzLasyk/go-lambda-users/internal/dbadmin/adapters/inbound/cloudformation"
	"github.com/GrzegorzLasyk/go-lambda-users/internal/dbadmin/adapters/outbound/migrations"
	"github.com/GrzegorzLasyk/go-lambda-users/internal/dbadmin/adapters/outbound/postgres"
	"github.com/GrzegorzLasyk/go-lambda-users/internal/dbadmin/adapters/outbound/secretsmanager"
	"github.com/GrzegorzLasyk/go-lambda-users/internal/dbadmin/application"
	"github.com/GrzegorzLasyk/go-lambda-users/internal/dbadmin/certs"
)

func main() {
	ctx := context.Background()

	region := os.Getenv("AWS_REGION")
	if region == "" {
		log.Fatal("AWS_REGION environment variable is required")
	}

	// ==========================================
	// AWS Secrets Manager adapter
	// ==========================================

	secretsClient, err := secretsmanager.NewAWSClient(
		ctx,
		region,
	)
	if err != nil {
		log.Fatal("initialize Secrets Manager client")
	}

	credentialsAdapter, err := secretsmanager.NewCredentialsAdapter(
		secretsClient,
	)
	if err != nil {
		log.Fatal("initialize credentials adapter")
	}

	// ==========================================
	// PostgreSQL bootstrap adapter
	// ==========================================

	bootstrapAdapter, err := postgres.NewBootstrapper(
		certs.RDSCABundle,
	)
	if err != nil {
		log.Fatal("initialize PostgreSQL bootstrap adapter")
	}

	// ==========================================
	// PostgreSQL migration adapter
	// ==========================================

	migrationAdapter, err := migrations.NewRunner(
		certs.RDSCABundle,
	)
	if err != nil {
		log.Fatal("initialize migration adapter")
	}

	// ==========================================
	// Application use case
	// ==========================================

	initializeDatabase := application.NewInitializeDatabase(
		credentialsAdapter,
		bootstrapAdapter,
		migrationAdapter,
	)

	// ==========================================
	// CloudFormation inbound adapter
	// ==========================================

	handler, err := cloudformation.NewHandler(
		initializeDatabase,
	)
	if err != nil {
		log.Fatal("initialize CloudFormation handler")
	}

	// ==========================================
	// AWS Lambda runtime
	// ==========================================

	lambda.Start(handler.Handle)
}
