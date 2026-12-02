package lambda

import (
	"context"

	"github.com/GrzegorzLasyk/go-lambda-users/internal/domain"
	"github.com/GrzegorzLasyk/go-lambda-users/internal/ports/inbound"
)

type Handler struct {
	listUsers inbound.ListUsers
}

func NewHandler(listUsers inbound.ListUsers) *Handler {
	return &Handler{
		listUsers: listUsers,
	}
}

func (h *Handler) Handle(
	ctx context.Context,
) ([]domain.User, error) {
	return h.listUsers.Execute(ctx)
}
