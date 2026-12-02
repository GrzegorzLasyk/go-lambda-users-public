package application

import (
	"context"

	"github.com/GrzegorzLasyk/go-lambda-users/internal/domain"
	"github.com/GrzegorzLasyk/go-lambda-users/internal/ports/outbound"
)

type ListUsersUseCase struct {
	repository outbound.UserRepository
}

func NewListUsersUseCase(repository outbound.UserRepository) *ListUsersUseCase {
	return &ListUsersUseCase{
		repository: repository,
	}
}

func (uc *ListUsersUseCase) Execute(ctx context.Context) ([]domain.User, error) {
	return uc.repository.ListUsers(ctx)
}
