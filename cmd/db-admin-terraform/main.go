package main

import (
	"context"
	"log"
	"os"

	"github.com/aws/aws-lambda-go/lambda"

	terraformadapter "github.com/GrzegorzLasyk/go-lambda-users/internal/dbadmin/adapters/inbound/terraform"
	"github.com/GrzegorzLasyk/go-lambda-users/internal/dbadmin/adapters/outbound/migrations"
	"github.com/GrzegorzLasyk/go-lambda-users/internal/dbadmin/adapters/outbound/postgres"
	"github.com/GrzegorzLasyk/go-lambda-users/internal/dbadmin/adapters/outbound/secretsmanager"
	"github.com/GrzegorzLasyk/go-lambda-users/internal/dbadmin/application"
	"github.com/GrzegorzLasyk/go-lambda-users/internal/dbadmin/certs"
)

// Separate composition root: the existing CloudFormation Lambda is unchanged.
func main() {
	ctx := context.Background()
	region := os.Getenv("AWS_REGION")
	if region == "" {
		log.Fatal("AWS_REGION environment variable is required")
	}

	secretsClient, err := secretsmanager.NewAWSClient(ctx, region)
	if err != nil {
		log.Fatal("initialize Secrets Manager client")
	}
	credentialsAdapter, err := secretsmanager.NewCredentialsAdapter(secretsClient)
	if err != nil {
		log.Fatal("initialize credentials adapter")
	}
	bootstrapAdapter, err := postgres.NewBootstrapper(certs.RDSCABundle)
	if err != nil {
		log.Fatal("initialize PostgreSQL bootstrap adapter")
	}
	migrationAdapter, err := migrations.NewRunner(certs.RDSCABundle)
	if err != nil {
		log.Fatal("initialize migration adapter")
	}

	initializeDatabase := application.NewInitializeDatabase(
		credentialsAdapter,
		bootstrapAdapter,
		migrationAdapter,
	)
	handler, err := terraformadapter.NewHandler(initializeDatabase)
	if err != nil {
		log.Fatal("initialize Terraform handler")
	}

	lambda.Start(handler.Handle)
}
