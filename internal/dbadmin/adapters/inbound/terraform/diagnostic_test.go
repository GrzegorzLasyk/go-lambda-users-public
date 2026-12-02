package terraform

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/GrzegorzLasyk/go-lambda-users/internal/dbadmin/application"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestSafeDiagnosticDoesNotRevealPassword(t *testing.T) {
	secret := "never-print-this-password"
	cases := []struct {
		name string
		err  error
		want string
	}{
		{"SQLSTATE", &application.StageError{Stage: "bootstrap_roles", Err: &pgconn.PgError{Code: "42710", Message: secret}}, "stage=bootstrap_roles category=postgres sqlstate=42710"},
		{"unclassified", &application.StageError{Stage: "apply_migrations", Err: errors.New(secret)}, "stage=apply_migrations category=unclassified"},
		{"cancelled", &application.StageError{Stage: "read_master_secret", Err: context.Canceled}, "stage=read_master_secret category=cancelled"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := safeDiagnostic(tc.err)
			if got != tc.want {
				t.Fatalf("got %q; want %q", got, tc.want)
			}
			if strings.Contains(got, secret) {
				t.Fatal("diagnostic exposed secret")
			}
		})
	}
}
