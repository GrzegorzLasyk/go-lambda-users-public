package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	lambdaadapter "github.com/GrzegorzLasyk/go-lambda-users/internal/adapters/inbound/lambda"
	"github.com/GrzegorzLasyk/go-lambda-users/internal/adapters/outbound/postgres"
	"github.com/GrzegorzLasyk/go-lambda-users/internal/adapters/outbound/secretsmanager"
	"github.com/GrzegorzLasyk/go-lambda-users/internal/application"
	"github.com/GrzegorzLasyk/go-lambda-users/internal/dbadmin/certs"

	awslambda "github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	awssecretsmanager "github.com/aws/aws-sdk-go-v2/service/secretsmanager"
)

// databaseConfig contains non-sensitive database settings.
//
// Database credentials are retrieved separately from
// AWS Secrets Manager and are never stored in environment
// variables.
type databaseConfig struct {
	Host      string
	Port      uint16
	Name      string
	SecretARN string
}

func main() {
	if err := run(); err != nil {
		log.Fatalf("initialize users Lambda: %v", err)
	}
}

// run configures the application and starts the Lambda handler.
//
// Dependencies are initialized once per Lambda execution
// environment and can be reused across invocations.
func run() error {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		8*time.Second,
	)
	defer cancel()

	database, err := loadDatabaseConfig()
	if err != nil {
		return fmt.Errorf("load database configuration: %w", err)
	}

	awsConfig, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return fmt.Errorf("load AWS configuration: %w", err)
	}

	secretsClient := awssecretsmanager.NewFromConfig(awsConfig)

	credentialsProvider, err := secretsmanager.NewCredentialsProvider(
		secretsClient,
	)
	if err != nil {
		return fmt.Errorf("create credentials provider: %w", err)
	}

	credentials, err := credentialsProvider.GetCredentials(
		ctx,
		database.SecretARN,
	)
	if err != nil {
		return fmt.Errorf("get application database credentials: %w", err)
	}

	pool, err := postgres.NewPool(
		ctx,
		postgres.PoolConfig{
			Host:        database.Host,
			Port:        database.Port,
			Database:    database.Name,
			Username:    credentials.Username,
			Password:    credentials.Password,
			CABundlePEM: certs.RDSCABundle,
		},
	)
	if err != nil {
		return fmt.Errorf("create PostgreSQL connection pool: %w", err)
	}

	// A newly created pgxpool does not guarantee that
	// the database is reachable. Verify connectivity
	// before accepting Lambda invocations.
	pingCtx, pingCancel := context.WithTimeout(
		ctx,
		3*time.Second,
	)
	defer pingCancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()

		// Do not expose raw connection errors because
		// they may contain connection configuration.
		return errors.New("PostgreSQL connectivity check failed")
	}

	log.Print("PostgreSQL connection pool initialized")

	repository := postgres.NewUserRepository(pool)
	useCase := application.NewListUsersUseCase(repository)
	handler := lambdaadapter.NewHandler(useCase)

	log.Print("Users Lambda initialized successfully")

	awslambda.Start(handler.Handle)

	return nil
}

// loadDatabaseConfig reads non-sensitive values provided
// by the CloudFormation Lambda environment configuration.
func loadDatabaseConfig() (databaseConfig, error) {
	host := strings.TrimSpace(os.Getenv("DATABASE_HOST"))
	name := strings.TrimSpace(os.Getenv("DATABASE_NAME"))
	secretARN := strings.TrimSpace(os.Getenv("APP_SECRET_ARN"))
	portText := strings.TrimSpace(os.Getenv("DATABASE_PORT"))

	if host == "" {
		return databaseConfig{}, errors.New("DATABASE_HOST is required")
	}

	if name == "" {
		return databaseConfig{}, errors.New("DATABASE_NAME is required")
	}

	if secretARN == "" {
		return databaseConfig{}, errors.New("APP_SECRET_ARN is required")
	}

	port, err := strconv.ParseUint(portText, 10, 16)
	if err != nil || port == 0 {
		return databaseConfig{}, errors.New("invalid DATABASE_PORT")
	}

	return databaseConfig{
		Host:      host,
		Port:      uint16(port),
		Name:      name,
		SecretARN: secretARN,
	}, nil
}
