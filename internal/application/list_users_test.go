package application

import (
	"context"
	"errors"
	"testing"

	"github.com/GrzegorzLasyk/go-lambda-users/internal/domain"
)

type fakeUserRepository struct {
	users []domain.User
	err   error
}

func (f *fakeUserRepository) ListUsers(
	ctx context.Context,
) ([]domain.User, error) {
	return f.users, f.err
}

func TestListUsersUseCase_Success(t *testing.T) {
	expected := []domain.User{
		{ID: 1, Name: "John", Email: "john@example.com"},
		{ID: 2, Name: "Alice", Email: "alice@example.com"},
	}

	repository := &fakeUserRepository{
		users: expected,
	}

	useCase := NewListUsersUseCase(repository)

	users, err := useCase.Execute(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(users) != len(expected) {
		t.Fatalf("expected %d users, got %d", len(expected), len(users))
	}

	for i := range expected {
		if users[i] != expected[i] {
			t.Fatalf("unexpected user at %d: %+v", i, users[i])
		}
	}
}

func TestListUsersUseCase_RepositoryError(t *testing.T) {
	expectedErr := errors.New("repository unavailable")

	repository := &fakeUserRepository{
		err: expectedErr,
	}

	useCase := NewListUsersUseCase(repository)

	_, err := useCase.Execute(context.Background())
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected %v, got %v", expectedErr, err)
	}
}
