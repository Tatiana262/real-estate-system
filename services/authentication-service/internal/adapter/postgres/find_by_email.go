package postgresadapter

import (
	"authentication-service/internal/contextkeys"
	"authentication-service/internal/domain/entity"
	"authentication-service/internal/service/outgoingport"
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// FindByEmail находит пользователя по email.
// Возвращает (nil, nil), если пользователь не найден.
// Возвращает (nil, error), если произошла ошибка БД.
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component": "UserRepository",
		"method":    "FindByEmail",
		"email":     email,
	})
	
	query := `SELECT id, email, password_hash, role, created_at FROM users WHERE email = $1`

	logger.Debug(ctx, "Executing query to find user by email.", nil)

	var user entity.User
	err := r.pool.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// logger.Warn(ctx, "User not found by email", nil)
			return nil, fmt.Errorf("%w: %v", outgoingport.ErrNotFound, err) 
		}
		// logger.Error(ctx, "Failed to find user by email", err, nil)
		return nil, fmt.Errorf("%w: %v", outgoingport.ErrDatabaseAccess, err)
	}

	logger.Debug(ctx, "User found by email.", outgoingport.Fields{"user_id": user.ID.String()})
	return &user, nil
}
