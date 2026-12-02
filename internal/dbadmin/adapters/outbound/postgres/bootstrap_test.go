package postgres

import (
	"testing"

	"github.com/GrzegorzLasyk/go-lambda-users/internal/dbadmin/ports/outbound"
)

func TestBootstrapInputRejectsUnexpectedAppRole(t *testing.T) {
	conn := outbound.DatabaseConnection{Host: "db.internal", Port: 5432, Name: "usersdb"}
	master := outbound.Credentials{Username: "admin", Password: "admin-pass"}
	for _, username := range []string{"postgres", "not_users_app", ""} {
		err := validateInput(conn, master, outbound.Credentials{Username: username, Password: "app-pass"})
		if err == nil {
			t.Fatalf("role %q should be rejected", username)
		}
	}
	if err := validateInput(conn, master, outbound.Credentials{Username: "users_app", Password: "app-pass"}); err != nil {
		t.Fatalf("expected valid role: %v", err)
	}
}
