package outbound

import (
	"context"

	"github.com/GrzegorzLasyk/go-lambda-users/internal/domain"
)

type UserRepository interface {
	ListUsers(ctx context.Context) ([]domain.User, error)
}
