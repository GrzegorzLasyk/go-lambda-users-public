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

	"github.com/jackc/pgx/v5"

	"github.com/GrzegorzLasyk/go-lambda-users/internal/dbadmin/ports/outbound"
)

const (
	applicationRole            = "users_app"
	roleBootstrapLockKey int64 = 710052024
)

// Bootstrapper implements the RoleBootstrapper outbound port.
//
// It connects as the RDS administrator, creates or updates
// the application role, and grants database CONNECT access.
type Bootstrapper struct {
	rootCAs *x509.CertPool
}

// Compile-time verification of the outbound port.
var _ outbound.RoleBootstrapper = (*Bootstrapper)(nil)

// NewBootstrapper configures TLS certificate verification
// using a trusted Amazon RDS CA certificate bundle.
func NewBootstrapper(caPEM []byte) (*Bootstrapper, error) {
	if len(caPEM) == 0 {
		return nil, errors.New("RDS CA certificate is required")
	}

	rootCAs := x509.NewCertPool()

	if !rootCAs.AppendCertsFromPEM(caPEM) {
		return nil, errors.New("invalid RDS CA certificate")
	}

	return &Bootstrapper{
		rootCAs: rootCAs,
	}, nil
}

// Bootstrap prepares the application database role.
//
// The operation is designed to be repeatable. Existing roles
// have their password updated to match Secrets Manager.
//
// Credentials and SQL statements containing passwords
// must never be logged.
func (b *Bootstrapper) Bootstrap(
	ctx context.Context,
	connection outbound.DatabaseConnection,
	masterCredentials outbound.Credentials,
	appCredentials outbound.Credentials,
) error {
	if err := validateInput(
		connection,
		masterCredentials,
		appCredentials,
	); err != nil {
		return err
	}

	if b == nil || b.rootCAs == nil {
		return errors.New("PostgreSQL bootstrapper is not configured")
	}

	config, err := newConnectionConfig(
		connection,
		masterCredentials,
		b.rootCAs,
	)
	if err != nil {
		return err
	}

	conn, err := pgx.ConnectConfig(ctx, config)
	if err != nil {
		return fmt.Errorf("connect to PostgreSQL for bootstrap: %w", err)
	}
	defer conn.Close(context.Background())

	// Hold the same transaction-scoped lock through the role check, DDL and
	// CONNECT grant. Concurrent bootstrap requests must not both CREATE ROLE.
	tx, err := conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin role bootstrap transaction: %w", err)
	}
	defer tx.Rollback(context.Background())

	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", roleBootstrapLockKey); err != nil {
		return fmt.Errorf("acquire role bootstrap lock: %w", err)
	}

	var exists bool
	var superuser, createDB, createRole, replication, bypassRLS, canLogin bool
	err = tx.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM pg_roles WHERE rolname = $1),
		       COALESCE((SELECT rolsuper FROM pg_roles WHERE rolname = $1), false),
		       COALESCE((SELECT rolcreatedb FROM pg_roles WHERE rolname = $1), false),
		       COALESCE((SELECT rolcreaterole FROM pg_roles WHERE rolname = $1), false),
		       COALESCE((SELECT rolreplication FROM pg_roles WHERE rolname = $1), false),
		       COALESCE((SELECT rolbypassrls FROM pg_roles WHERE rolname = $1), false),
		       COALESCE((SELECT rolcanlogin FROM pg_roles WHERE rolname = $1), false)
	`, appCredentials.Username).Scan(
		&exists, &superuser, &createDB, &createRole, &replication, &bypassRLS, &canLogin,
	)
	if err != nil {
		return fmt.Errorf("inspect application role: %w", err)
	}

	if exists {
		if superuser || createDB || createRole || replication || bypassRLS || !canLogin {
			return errors.New("application role has unexpected attributes; manual security review required")
		}
		var memberOfOtherRole bool
		err = tx.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM pg_auth_members m
				JOIN pg_roles r ON r.oid = m.member
				WHERE r.rolname = $1
			)
		`, appCredentials.Username).Scan(&memberOfOtherRole)
		if err != nil {
			return fmt.Errorf("inspect application role memberships: %w", err)
		}
		if memberOfOtherRole {
			return errors.New("application role has unexpected memberships; manual security review required")
		}
	}

	// PostgreSQL does not accept bind parameters in CREATE/ALTER ROLE.
	// format(%I, %L) safely quotes the identifier and password literal.
	// Do not log the resulting statement, even when execution fails.
	var statement string
	if exists {
		err = tx.QueryRow(ctx, `SELECT format(
			'ALTER ROLE %I WITH LOGIN PASSWORD %L', $1::text, $2::text
		)`, appCredentials.Username, appCredentials.Password).Scan(&statement)
	} else {
		err = tx.QueryRow(ctx, `SELECT format(
			'CREATE ROLE %I WITH LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD %L',
			$1::text, $2::text
		)`, appCredentials.Username, appCredentials.Password).Scan(&statement)
	}
	if err != nil {
		return fmt.Errorf("prepare application role statement: %w", err)
	}
	if _, err := tx.Exec(ctx, statement); err != nil {
		return fmt.Errorf("execute application role statement: %w", err)
	}

	databaseIdentifier := pgx.Identifier{connection.Name}.Sanitize()
	roleIdentifier := pgx.Identifier{appCredentials.Username}.Sanitize()
	grantSQL := fmt.Sprintf("GRANT CONNECT ON DATABASE %s TO %s", databaseIdentifier, roleIdentifier)
	if _, err := tx.Exec(ctx, grantSQL); err != nil {
		return fmt.Errorf("grant application role CONNECT: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit role bootstrap transaction: %w", err)
	}

	return nil
}

func validateInput(
	connection outbound.DatabaseConnection,
	master outbound.Credentials,
	app outbound.Credentials,
) error {
	if strings.TrimSpace(connection.Host) == "" ||
		connection.Port == 0 ||
		strings.TrimSpace(connection.Name) == "" {
		return errors.New("invalid database connection configuration")
	}

	if master.Username == "" || master.Password == "" {
		return errors.New("master credentials are incomplete")
	}

	if app.Username != applicationRole || app.Password == "" {
		return errors.New("invalid application credentials")
	}

	if master.Username == app.Username {
		return errors.New("administrator and application roles must differ")
	}

	return nil
}

func newConnectionConfig(
	connection outbound.DatabaseConnection,
	credentials outbound.Credentials,
	rootCAs *x509.CertPool,
) (*pgx.ConnConfig, error) {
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

	// Enforce TLS with CA and hostname verification.
	config.TLSConfig = &tls.Config{
		MinVersion: tls.VersionTLS12,
		ServerName: connection.Host,
		RootCAs:    rootCAs,
	}

	// Prevent fallback to connections with weaker TLS settings.
	config.Fallbacks = nil

	return config, nil
}
