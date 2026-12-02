package secretsmanager

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"

	"github.com/GrzegorzLasyk/go-lambda-users/internal/dbadmin/ports/outbound"
)

// SecretReader defines the AWS Secrets Manager operation
// required by this adapter.
type SecretReader interface {
	GetSecretValue(
		ctx context.Context,
		input *secretsmanager.GetSecretValueInput,
		options ...func(*secretsmanager.Options),
	) (*secretsmanager.GetSecretValueOutput, error)
}

// CredentialsAdapter implements the CredentialsProvider
// outbound port using AWS Secrets Manager.
type CredentialsAdapter struct {
	client SecretReader
}

// DatabaseSecret represents the expected JSON structure
// stored in AWS Secrets Manager.
type DatabaseSecret struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// NewCredentialsAdapter creates a Secrets Manager adapter.
func NewCredentialsAdapter(
	client SecretReader,
) (*CredentialsAdapter, error) {
	if client == nil {
		return nil, errors.New("secrets manager client is required")
	}

	return &CredentialsAdapter{
		client: client,
	}, nil
}

// NewAWSClient initializes an AWS Secrets Manager client.
//
// The AWS SDK uses the standard credential provider chain.
// Inside Lambda, credentials are obtained from the
// Lambda execution role.
func NewAWSClient(
	ctx context.Context,
	region string,
) (*secretsmanager.Client, error) {
	if strings.TrimSpace(region) == "" {
		return nil, errors.New("AWS region is required")
	}

	cfg, err := config.LoadDefaultConfig(
		ctx,
		config.WithRegion(region),
	)
	if err != nil {
		return nil, fmt.Errorf("load AWS configuration: %w", err)
	}

	return secretsmanager.NewFromConfig(cfg), nil
}

// Compile-time verification that CredentialsAdapter
// implements the outbound port.
var _ outbound.CredentialsProvider = (*CredentialsAdapter)(nil)

// GetCredentials retrieves PostgreSQL credentials from
// AWS Secrets Manager.
//
// Secrets must contain JSON with username and password.
//
// Passwords and secret contents must never be logged.
func (a *CredentialsAdapter) GetCredentials(
	ctx context.Context,
	secretARN string,
) (outbound.Credentials, error) {
	if a == nil || a.client == nil {
		return outbound.Credentials{},
			errors.New("secrets manager adapter is not configured")
	}

	if strings.TrimSpace(secretARN) == "" {
		return outbound.Credentials{},
			errors.New("secret ARN is required")
	}

	result, err := a.client.GetSecretValue(
		ctx,
		&secretsmanager.GetSecretValueInput{
			SecretId: aws.String(secretARN),
		},
	)
	if err != nil {
		// Do not return raw secret contents or credentials.
		return outbound.Credentials{},
			fmt.Errorf("retrieve database credentials: %w", err)
	}

	if result == nil || result.SecretString == nil {
		return outbound.Credentials{},
			errors.New("database secret has no SecretString")
	}

	var secret DatabaseSecret

	if err := json.Unmarshal(
		[]byte(aws.ToString(result.SecretString)),
		&secret,
	); err != nil {
		return outbound.Credentials{},
			errors.New("database secret contains invalid JSON")
	}

	if secret.Username == "" {
		return outbound.Credentials{},
			errors.New("database secret username is empty")
	}

	if secret.Password == "" {
		return outbound.Credentials{},
			errors.New("database secret password is empty")
	}

	return outbound.Credentials{
		Username: secret.Username,
		Password: secret.Password,
	}, nil
}
