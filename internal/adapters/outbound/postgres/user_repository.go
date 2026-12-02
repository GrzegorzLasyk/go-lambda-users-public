package postgres

import (
	"context"
	"fmt"

	"github.com/GrzegorzLasyk/go-lambda-users/internal/domain"
	"github.com/GrzegorzLasyk/go-lambda-users/internal/ports/outbound"
	"github.com/jackc/pgx/v5/pgxpool"
)

// UserRepository implements the UserRepository outbound port
// using PostgreSQL as the data source.
type UserRepository struct {
	pool *pgxpool.Pool
}

// Compile-time check that UserRepository implements
// the outbound port.
var _ outbound.UserRepository = (*UserRepository)(nil)

// NewUserRepository creates a PostgreSQL repository.
//
// The connection pool is created and managed by the
// composition root, not by the repository.
func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		pool: pool,
	}
}

// ListUsers retrieves all users from PostgreSQL.
//
// The returned users are ordered by their ID to ensure
// deterministic API responses.
func (r *UserRepository) ListUsers(
	ctx context.Context,
) ([]domain.User, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if r == nil || r.pool == nil {
		return nil, fmt.Errorf("postgres user repository is not configured")
	}

	const query = `
		SELECT id, name, email
		FROM public.users
		ORDER BY id
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query users: %w", err)
	}
	defer rows.Close()

	users := make([]domain.User, 0)

	for rows.Next() {
		var user domain.User

		if err := rows.Scan(
			&user.ID,
			&user.Name,
			&user.Email,
		); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}

	return users, nil
}
