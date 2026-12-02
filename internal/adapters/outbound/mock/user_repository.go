package mock

import (
	"context"

	"github.com/GrzegorzLasyk/go-lambda-users/internal/domain"
)

type UserRepository struct{}

func NewUserRepository() *UserRepository {
	return &UserRepository{}
}

func (r *UserRepository) ListUsers(
	ctx context.Context,
) ([]domain.User, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return []domain.User{
		{
			ID:    1,
			Name:  "John",
			Email: "john@example.com",
		},
		{
			ID:    2,
			Name:  "Alice",
			Email: "alice@example.com",
		},
		{
			ID:    3,
			Name:  "Bob",
			Email: "bob@example.com",
		},
	}, nil
}
