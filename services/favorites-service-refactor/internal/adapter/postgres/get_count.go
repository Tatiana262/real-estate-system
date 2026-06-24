package postgresadapter

import (
	"context"
	"fmt"

	"favorites-service-refactor/internal/contextkeys"
	"favorites-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

func (r *PostgresFavoritesRepository) GetFavoritesCount(ctx context.Context, userID uuid.UUID) (uint64, error) {
	logger := contextkeys.LoggerFromContext(ctx)
	repoLogger := logger.WithFields(outgoingport.Fields{
		"component": "PostgresFavoritesRepository",
		"method":    "GetFavoritesCount",
		"user_id":   userID,
	})

	dataQuery := "SELECT COUNT(*) FROM user_favorites WHERE user_id = $1"
	var count uint64
	err := r.pool.QueryRow(ctx, dataQuery, userID).Scan(&count)
	if err != nil {
		repoLogger.Error(ctx, "Failed to execute count query", err, nil)
		return 0, fmt.Errorf("%w: failed to execute count query: %v", outgoingport.ErrDatabaseAccess, err)
	}

	return count, nil
}
