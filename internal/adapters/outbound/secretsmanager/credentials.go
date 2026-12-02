package secretsmanager

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
)

// Credentials contains PostgreSQL application credentials.
//
// Never log or expose the Password field.
type Credentials struct {
	Username string
	Password string
}

// CredentialsProvider retrieves database credentials
// from AWS Secrets Manager.
type CredentialsProvider struct {
	client *secretsmanager.Client
}

// NewCredentialsProvider creates a Secrets Manager adapter.
func NewCredentialsProvider(
	client *secretsmanager.Client,
) (*CredentialsProvider, error) {
	if client == nil {
		return nil, errors.New("Secrets Manager client is required")
	}

	return &CredentialsProvider{
		client: client,
	}, nil
}

// GetCredentials retrieves credentials stored as a JSON
// secret containing username and password fields.
func (p *CredentialsProvider) GetCredentials(
	ctx context.Context,
	secretARN string,
) (Credentials, error) {
	if p == nil || p.client == nil {
		return Credentials{},
			errors.New("credentials provider is not configured")
	}

	if strings.TrimSpace(secretARN) == "" {
		return Credentials{},
			errors.New("secret ARN is required")
	}

	result, err := p.client.GetSecretValue(
		ctx,
		&secretsmanager.GetSecretValueInput{
			SecretId: aws.String(secretARN),
		},
	)
	if err != nil {
		return Credentials{},
			fmt.Errorf("retrieve database credentials: %w", err)
	}

	if result.SecretString == nil {
		return Credentials{},
			errors.New("database secret has no SecretString")
	}

	var credentials Credentials

	if err := json.Unmarshal(
		[]byte(*result.SecretString),
		&struct {
			Username *string `json:"username"`
			Password *string `json:"password"`
		}{
			Username: &credentials.Username,
			Password: &credentials.Password,
		},
	); err != nil {
		// Do not include raw JSON or secret values in errors.
		return Credentials{},
			errors.New("database secret contains invalid JSON")
	}

	if strings.TrimSpace(credentials.Username) == "" {
		return Credentials{},
			errors.New("database secret has no username")
	}

	if credentials.Password == "" {
		return Credentials{},
			errors.New("database secret has no password")
	}

	return credentials, nil
}
