package postgresadapter

import (
	"context"
	"errors"
	"fmt"

	"authentication-service/internal/contextkeys"
	"authentication-service/internal/domain/entity"
	"authentication-service/internal/service/outgoingport"

	"github.com/jackc/pgx/v5"
)

func (r *UserRepository) FindByID(ctx context.Context, id string) (*entity.User, error) {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component": "UserRepository",
		"method":    "FindByID",
		"user_id":   id,
	})

	query := `SELECT id, email, password_hash, role, created_at FROM users WHERE id = $1`

	logger.Debug(ctx, "Executing query to find user by ID.", nil)

	var user entity.User
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// logger.Warn(ctx, "User not found by ID", nil)
			return nil, fmt.Errorf("%w: %v", outgoingport.ErrNotFound, err)
		}
		// logger.Error(ctx, "Failed to find user by ID", err, nil)
		return nil, fmt.Errorf("%w: %v", outgoingport.ErrDatabaseAccess, err)
	}

	logger.Debug(ctx, "User found by ID", nil)
	return &user, nil
}
