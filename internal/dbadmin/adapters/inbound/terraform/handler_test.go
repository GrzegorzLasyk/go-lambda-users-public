package terraform

import (
	"context"
	"errors"
	"testing"

	"github.com/GrzegorzLasyk/go-lambda-users/internal/dbadmin/ports/inbound"
)

type fakeInitializer struct {
	request inbound.InitializeDatabaseRequest
	calls   int
	err     error
}

func (f *fakeInitializer) Initialize(_ context.Context, request inbound.InitializeDatabaseRequest) error {
	f.calls++
	f.request = request
	return f.err
}

func TestHandleInitialize(t *testing.T) {
	fake := &fakeInitializer{}
	handler, err := NewHandler(fake)
	if err != nil {
		t.Fatal(err)
	}

	result, err := handler.Handle(context.Background(), Event{
		Operation:       "initialize",
		DatabaseHost:    "db.internal",
		DatabasePort:    5432,
		DatabaseName:    "usersdb",
		MasterSecretARN: "arn:master",
		AppSecretARN:    "arn:app",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "SUCCESS" || fake.calls != 1 {
		t.Fatalf("unexpected result or call count: %+v calls=%d", result, fake.calls)
	}
	if fake.request.DatabasePort != 5432 || fake.request.AppSecretARN != "arn:app" {
		t.Fatalf("unexpected use case request: %+v", fake.request)
	}
}

func TestRejectUnsupportedOperation(t *testing.T) {
	fake := &fakeInitializer{}
	handler, err := NewHandler(fake)
	if err != nil {
		t.Fatal(err)
	}
	_, err = handler.Handle(context.Background(), Event{Operation: "delete"})
	if err == nil || fake.calls != 0 {
		t.Fatalf("expected rejection without calling use case; err=%v calls=%d", err, fake.calls)
	}
}

func TestDoNotExposeUseCaseError(t *testing.T) {
	fake := &fakeInitializer{err: errors.New("private database password must not appear")}
	handler, err := NewHandler(fake)
	if err != nil {
		t.Fatal(err)
	}
	_, err = handler.Handle(context.Background(), Event{Operation: "initialize"})
	if err == nil || err.Error() != "database initialization failed" {
		t.Fatalf("unexpected public error: %v", err)
	}
}

func TestNewHandlerRequiresUseCase(t *testing.T) {
	if _, err := NewHandler(nil); err == nil {
		t.Fatal("expected constructor error")
	}
}
