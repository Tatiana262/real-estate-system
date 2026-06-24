package postgresadapter

import (
	"context"
	"fmt"

	"favorites-service-refactor/internal/contextkeys"
	"favorites-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

// Remove удаляет запись из user_favorites.
func (r *PostgresFavoritesRepository) Remove(ctx context.Context, userID, masterObjectID uuid.UUID) error {
	logger := contextkeys.LoggerFromContext(ctx)
	repoLogger := logger.WithFields(outgoingport.Fields{
		"component":        "PostgresFavoritesRepository",
		"method":           "Remove",
		"user_id":          userID,
		"master_object_id": masterObjectID,
	})

	repoLogger.Debug(ctx, "Attempting to remove from favorites.", nil)
	query := `DELETE FROM user_favorites WHERE user_id = $1 AND master_object_id = $2`

	// Exec возвращает CommandTag, который можно проверить, чтобы узнать, была ли удалена строка.
	// Но для простоты можно просто проверить на ошибку.
	cmdTag, err := r.pool.Exec(ctx, query, userID, masterObjectID)
	if err != nil {
		repoLogger.Error(ctx, "Failed to remove favorite", err, outgoingport.Fields{"query": query})
		return fmt.Errorf("%w: %v", outgoingport.ErrDatabaseAccess, err)
	}

	if cmdTag.RowsAffected() == 0 {
		repoLogger.Warn(ctx, "Attempted to remove a favorite that did not exist.", nil)
	} else {
		repoLogger.Debug(ctx, "Successfully removed from favorites.", nil)
	}
	return nil
}
