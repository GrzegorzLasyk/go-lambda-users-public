package postgres

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PoolConfig contains database connection parameters.
//
// Credentials must be obtained securely, for example
// from AWS Secrets Manager.
type PoolConfig struct {
	Host        string
	Port        uint16
	Database    string
	Username    string
	Password    string
	CABundlePEM []byte
}

// NewPool creates a PostgreSQL connection pool with
// verified TLS and conservative limits for AWS Lambda.
//
// The caller owns the pool and is responsible for
// closing it when it is no longer needed.
func NewPool(
	ctx context.Context,
	input PoolConfig,
) (*pgxpool.Pool, error) {
	if err := validatePoolConfig(input); err != nil {
		return nil, err
	}

	roots := x509.NewCertPool()

	if ok := roots.AppendCertsFromPEM(
		input.CABundlePEM,
	); !ok {
		return nil, errors.New("invalid RDS CA bundle")
	}

	address := net.JoinHostPort(
		input.Host,
		strconv.FormatUint(uint64(input.Port), 10),
	)

	connectionURL := &url.URL{
		Scheme: "postgres",
		User: url.UserPassword(
			input.Username,
			input.Password,
		),
		Host: address,
		Path: "/" + input.Database,
	}

	parameters := connectionURL.Query()
	parameters.Set("sslmode", "verify-full")
	parameters.Set("connect_timeout", "5")
	connectionURL.RawQuery = parameters.Encode()

	config, err := pgxpool.ParseConfig(
		connectionURL.String(),
	)
	if err != nil {
		// A parser error may contain the connection URL.
		// Never include it in returned error messages.
		return nil, errors.New("invalid PostgreSQL connection configuration")
	}

	config.ConnConfig.TLSConfig = &tls.Config{
		MinVersion: tls.VersionTLS12,
		ServerName: input.Host,
		RootCAs:    roots,
	}

	// Do not fall back to unverified or plaintext connections.
	config.ConnConfig.Fallbacks = nil

	// Keep the number of database connections low.
	// Every Lambda execution environment has its own pool.
	config.MaxConns = 2
	config.MinConns = 0

	config.MaxConnLifetime = 30 * time.Minute
	config.MaxConnIdleTime = 5 * time.Minute
	config.HealthCheckPeriod = time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf(
			"create PostgreSQL connection pool: %w",
			err,
		)
	}

	return pool, nil
}

func validatePoolConfig(input PoolConfig) error {
	if strings.TrimSpace(input.Host) == "" {
		return errors.New("PostgreSQL host is required")
	}

	if input.Port == 0 {
		return errors.New("PostgreSQL port is required")
	}

	if strings.TrimSpace(input.Database) == "" {
		return errors.New("PostgreSQL database name is required")
	}

	if strings.TrimSpace(input.Username) == "" {
		return errors.New("PostgreSQL username is required")
	}

	if input.Password == "" {
		return errors.New("PostgreSQL password is required")
	}

	if len(input.CABundlePEM) == 0 {
		return errors.New("RDS CA bundle is required")
	}

	return nil
}
