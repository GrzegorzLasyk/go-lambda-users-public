package inbound

import (
	"context"

	"github.com/GrzegorzLasyk/go-lambda-users/internal/domain"
)

type ListUsers interface {
	Execute(ctx context.Context) ([]domain.User, error)
}
