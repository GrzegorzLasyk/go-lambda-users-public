package terraform

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"

	"github.com/GrzegorzLasyk/go-lambda-users/internal/dbadmin/application"
	"github.com/aws/smithy-go"
	"github.com/jackc/pgx/v5/pgconn"
)

// safeDiagnostic logs only a known stage and a vetted error category/code.
// Never log err.Error(): PostgreSQL errors may include a SQL statement
// containing the database password or other private connection details.
func safeDiagnostic(err error) string {
	stage := "unknown"
	var stageErr *application.StageError
	if errors.As(err, &stageErr) {
		stage = stageErr.Stage
	}

	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return fmt.Sprintf("stage=%s category=timeout", stage)
	case errors.Is(err, context.Canceled):
		return fmt.Sprintf("stage=%s category=cancelled", stage)
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return fmt.Sprintf("stage=%s category=postgres sqlstate=%s", stage, pgErr.Code)
	}
	var awsErr smithy.APIError
	if errors.As(err, &awsErr) {
		// AWS error codes originate from the SDK; no service error text.
		return fmt.Sprintf("stage=%s category=aws_api code=%q", stage, awsErr.ErrorCode())
	}
	var certErr *tls.CertificateVerificationError
	if errors.As(err, &certErr) {
		return fmt.Sprintf("stage=%s category=tls_certificate", stage)
	}
	var caErr x509.UnknownAuthorityError
	if errors.As(err, &caErr) {
		return fmt.Sprintf("stage=%s category=tls_unknown_ca", stage)
	}
	var hostnameErr x509.HostnameError
	if errors.As(err, &hostnameErr) {
		return fmt.Sprintf("stage=%s category=tls_hostname", stage)
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return fmt.Sprintf("stage=%s category=dns", stage)
	}
	var netErr *net.OpError
	if errors.As(err, &netErr) {
		return fmt.Sprintf("stage=%s category=network", stage)
	}
	return fmt.Sprintf("stage=%s category=unclassified", stage)
}
