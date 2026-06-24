package postgresadapter

import (
	"context"
	"fmt"

	"authentication-service/internal/contextkeys"
	"authentication-service/internal/domain/entity"
	"authentication-service/internal/service/outgoingport"
)

// Create создает нового пользователя в БД.
func (r *UserRepository) Create(ctx context.Context, user *entity.User) error {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component": "UserRepository",
		"method":    "Create",
		"user_id":   user.ID.String(),
		"email":     user.Email,
	})

	query := `INSERT INTO users (id, email, password_hash, role, created_at) VALUES ($1, $2, $3, $4, $5)`

	logger.Debug(ctx, "Executing query to create user.", nil)

	_, err := r.pool.Exec(ctx, query, user.ID, user.Email, user.PasswordHash, user.Role, user.CreatedAt)
	if err != nil {
		logger.Error(ctx, "Failed to create user", err, nil)
		return fmt.Errorf("%w: %v", outgoingport.ErrDatabaseAccess, err)
	}

	logger.Debug(ctx, "User created successfully.", nil)
	return nil
}
