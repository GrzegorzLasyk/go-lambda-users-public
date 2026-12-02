package migrations

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/GrzegorzLasyk/go-lambda-users/internal/dbadmin/ports/outbound"
	"github.com/GrzegorzLasyk/go-lambda-users/migrations/schema"
)

const (
	// Unique advisory lock identifier for this project's migrations.
	migrationLockKey int64 = 710052023

	applicationRole = "users_app"
)

var migrationFilePattern = regexp.MustCompile(
	`^([0-9]{5})_[a-z0-9_]+\.sql$`,
)

// Runner implements the MigrationRunner outbound port.
type Runner struct {
	rootCAs *x509.CertPool
}

var _ outbound.MigrationRunner = (*Runner)(nil)

// Migration represents one versioned SQL script.
type Migration struct {
	Version  int64
	Name     string
	SQL      string
	Checksum string
}

// NewRunner creates a PostgreSQL migration runner with
// TLS certificate and hostname verification.
func NewRunner(caPEM []byte) (*Runner, error) {
	if len(caPEM) == 0 {
		return nil, errors.New("RDS CA certificate is required")
	}

	pool := x509.NewCertPool()

	if !pool.AppendCertsFromPEM(caPEM) {
		return nil, errors.New("invalid RDS CA certificate")
	}

	return &Runner{rootCAs: pool}, nil
}

// Apply runs pending migrations inside a transaction.
//
// Applied migrations are tracked in schema_migrations.
// A transaction-level advisory lock prevents concurrent
// migration executions by cooperating runners.
func (r *Runner) Apply(
	ctx context.Context,
	connection outbound.DatabaseConnection,
	credentials outbound.Credentials,
) error {
	if r == nil || r.rootCAs == nil {
		return errors.New("migration runner is not configured")
	}

	migrations, err := loadMigrations()
	if err != nil {
		return fmt.Errorf("load migrations: %w", err)
	}

	config, err := connectionConfig(
		connection,
		credentials,
		r.rootCAs,
	)
	if err != nil {
		return err
	}

	conn, err := pgx.ConnectConfig(ctx, config)
	if err != nil {
		return errors.New("unable to connect to PostgreSQL for migrations")
	}
	defer conn.Close(context.Background())

	tx, err := conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin migration transaction: %w", err)
	}
	defer tx.Rollback(context.Background())

	// Serialize migration runners before reading or updating
	// the migration history.
	_, err = tx.Exec(
		ctx,
		"SELECT pg_advisory_xact_lock($1)",
		migrationLockKey,
	)
	if err != nil {
		return fmt.Errorf("acquire migration lock: %w", err)
	}

	_, err = tx.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS public.schema_migrations (
			version BIGINT PRIMARY KEY,
			name TEXT NOT NULL,
			checksum TEXT NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`)
	if err != nil {
		return fmt.Errorf("create migration history: %w", err)
	}

	applied := make(map[int64]string)

	rows, err := tx.Query(ctx, `
		SELECT version, checksum
		FROM public.schema_migrations
	`)
	if err != nil {
		return fmt.Errorf("read migration history: %w", err)
	}

	for rows.Next() {
		var version int64
		var checksum string

		if err := rows.Scan(&version, &checksum); err != nil {
			rows.Close()
			return fmt.Errorf("scan migration history: %w", err)
		}

		applied[version] = checksum
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("iterate migration history: %w", err)
	}
	rows.Close()

	// Reject database versions that do not exist in this
	// package. This prevents running an older migration
	// binary against a newer database schema.
	known := make(map[int64]bool, len(migrations))
	for _, migration := range migrations {
		known[migration.Version] = true
	}

	for version := range applied {
		if !known[version] {
			return fmt.Errorf(
				"database contains unknown migration version %d",
				version,
			)
		}
	}

	for _, migration := range migrations {
		if checksum, exists := applied[migration.Version]; exists {
			if checksum != migration.Checksum {
				return fmt.Errorf(
					"migration %d checksum mismatch",
					migration.Version,
				)
			}

			continue
		}

		// Execute trusted, repository-controlled SQL.
		// Each migration file contains one SQL statement.
		_, err = tx.Exec(ctx, migration.SQL)
		if err != nil {
			return fmt.Errorf(
				"execute migration %d (%s): %w",
				migration.Version,
				migration.Name,
				err,
			)
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO public.schema_migrations
				(version, name, checksum)
			VALUES ($1, $2, $3)
		`,
			migration.Version,
			migration.Name,
			migration.Checksum,
		)
		if err != nil {
			return fmt.Errorf(
				"record migration %d: %w",
				migration.Version,
				err,
			)
		}
	}

	// The application only needs read access.
	// These grants are safe to execute repeatedly.
	role := pgx.Identifier{applicationRole}.Sanitize()

	_, err = tx.Exec(
		ctx,
		fmt.Sprintf(
			"GRANT USAGE ON SCHEMA public TO %s",
			role,
		),
	)
	if err != nil {
		return fmt.Errorf("grant schema usage: %w", err)
	}

	_, err = tx.Exec(
		ctx,
		fmt.Sprintf(
			"GRANT SELECT ON TABLE public.users TO %s",
			role,
		),
	)
	if err != nil {
		return fmt.Errorf("grant users table access: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit migrations: %w", err)
	}

	return nil
}

// loadMigrations reads SQL files embedded in the binary,
// validates their filenames and calculates SHA-256 hashes.
func loadMigrations() ([]Migration, error) {
	entries, err := fs.ReadDir(schema.Files, ".")
	if err != nil {
		return nil, fmt.Errorf("read embedded SQL files: %w", err)
	}

	var migrations []Migration
	seen := make(map[int64]bool)

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()

		if !strings.HasSuffix(name, ".sql") {
			continue
		}

		match := migrationFilePattern.FindStringSubmatch(name)
		if match == nil {
			return nil, fmt.Errorf(
				"invalid migration filename: %s",
				name,
			)
		}

		version, err := strconv.ParseInt(
			match[1], 10, 64,
		)
		if err != nil || version == 0 {
			return nil, fmt.Errorf(
				"invalid migration version in %s",
				name,
			)
		}

		if seen[version] {
			return nil, fmt.Errorf(
				"duplicate migration version %d",
				version,
			)
		}
		seen[version] = true

		content, err := fs.ReadFile(schema.Files, name)
		if err != nil {
			return nil, fmt.Errorf(
				"read migration %s: %w",
				name,
				err,
			)
		}

		sql := strings.TrimSpace(string(content))
		if sql == "" {
			return nil, fmt.Errorf(
				"migration %s is empty",
				name,
			)
		}

		hash := sha256.Sum256(content)

		migrations = append(migrations, Migration{
			Version:  version,
			Name:     name,
			SQL:      sql,
			Checksum: hex.EncodeToString(hash[:]),
		})
	}

	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})

	if len(migrations) == 0 {
		return nil, errors.New("no SQL migrations found")
	}

	return migrations, nil
}

// connectionConfig prepares an encrypted PostgreSQL
// connection and verifies the RDS server hostname.
func connectionConfig(
	connection outbound.DatabaseConnection,
	credentials outbound.Credentials,
	rootCAs *x509.CertPool,
) (*pgx.ConnConfig, error) {
	if strings.TrimSpace(connection.Host) == "" ||
		connection.Port == 0 ||
		strings.TrimSpace(connection.Name) == "" {
		return nil, errors.New("invalid database connection configuration")
	}

	if credentials.Username == "" || credentials.Password == "" {
		return nil, errors.New("database credentials are incomplete")
	}

	address := net.JoinHostPort(
		connection.Host,
		strconv.Itoa(int(connection.Port)),
	)

	dsn := &url.URL{
		Scheme: "postgres",
		User: url.UserPassword(
			credentials.Username,
			credentials.Password,
		),
		Host: address,
		Path: "/" + connection.Name,
	}

	query := dsn.Query()
	query.Set("sslmode", "require")
	query.Set("connect_timeout", "10")
	dsn.RawQuery = query.Encode()

	config, err := pgx.ParseConfig(dsn.String())
	if err != nil {
		return nil, errors.New("invalid PostgreSQL connection configuration")
	}

	config.TLSConfig = &tls.Config{
		MinVersion: tls.VersionTLS12,
		ServerName: connection.Host,
		RootCAs:    rootCAs,
	}

	config.Fallbacks = nil

	return config, nil
}
