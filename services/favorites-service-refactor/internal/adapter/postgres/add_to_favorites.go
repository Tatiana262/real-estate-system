package postgresadapter

import (
	"context"
	"errors"
	"fmt"

	"favorites-service-refactor/internal/contextkeys"
	"favorites-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

const uniqueViolation = "23505"

// Add добавляет запись в user_favorites.
func (r *PostgresFavoritesRepository) Add(ctx context.Context, userID, masterObjectID uuid.UUID) error {
	logger := contextkeys.LoggerFromContext(ctx)
	repoLogger := logger.WithFields(outgoingport.Fields{
		"component":        "PostgresFavoritesRepository",
		"method":           "Add",
		"user_id":          userID,
		"master_object_id": masterObjectID,
	})

	repoLogger.Debug(ctx, "Attempting to add to favorites.", nil)
	query := `INSERT INTO user_favorites (user_id, master_object_id) VALUES ($1, $2)`

	_, err := r.pool.Exec(ctx, query, userID, masterObjectID)
	if err != nil {
		// Проверяем на ошибку нарушения unique constraint (PRIMARY KEY).
		// Это означает, что такая запись уже существует. В данном случае это не ошибка.
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation { // 23505 - unique_violation
			repoLogger.Warn(ctx, "Favorite already exists, operation considered successful.", nil)
			return outgoingport.ErrFavoritesRecordAlreadyExists // Запись уже существует, считаем операцию успешной.
		}
		repoLogger.Error(ctx, "Failed to add favorite", err, outgoingport.Fields{"query": query})
		return fmt.Errorf("%w: %v", outgoingport.ErrDatabaseAccess, err)
	}

	repoLogger.Debug(ctx, "Successfully added to favorites.", nil)
	return nil
}
