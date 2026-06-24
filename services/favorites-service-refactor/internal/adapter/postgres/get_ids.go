package postgresadapter

import (
	"context"
	"fmt"

	"favorites-service-refactor/internal/contextkeys"
	"favorites-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

func (r *PostgresFavoritesRepository) GetFavoritesIdsByUser(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
	logger := contextkeys.LoggerFromContext(ctx)
	repoLogger := logger.WithFields(outgoingport.Fields{
		"component": "PostgresFavoritesRepository",
		"method":    "FindFavoritesIdsByUser",
		"user_id":   userID,
	})

	dataQuery := "SELECT master_object_id FROM user_favorites WHERE user_id = $1"
	rows, err := r.pool.Query(ctx, dataQuery, userID)
	if err != nil {
		repoLogger.Error(ctx, "Failed to query favorite IDs", err, nil)
		return nil, fmt.Errorf("%w: %v", outgoingport.ErrDatabaseAccess, err)
	}
	defer rows.Close()

	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			repoLogger.Error(ctx, "Failed to scan favorite ID row", err, nil)
			return nil, fmt.Errorf("%w: %v", outgoingport.ErrDataUnprocessable, err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		repoLogger.Error(ctx, "Error during favorite IDs iteration", err, nil)
		return nil, fmt.Errorf("%w: %v", outgoingport.ErrDatabaseAccess, err)
	}

	return ids, nil
}
