package postgresadapter

import (
	"context"
	"fmt"

	"favorites-service-refactor/internal/contextkeys"
	"favorites-service-refactor/internal/domain/entity"
	"favorites-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

// FindPaginatedByUser находит ID избранных объектов с пагинацией.
func (r *PostgresFavoritesRepository) GetPaginatedIdsByUser(ctx context.Context, userID uuid.UUID, limit, offset int) (*entity.FavoritesIdsPage, error) {
	logger := contextkeys.LoggerFromContext(ctx)
	repoLogger := logger.WithFields(outgoingport.Fields{
		"component": "PostgresFavoritesRepository",
		"method":    "FindPaginatedByUser",
		"user_id":   userID,
		"limit":     limit,
		"offset":    offset,
	})

	repoLogger.Debug(ctx, "Starting transaction to find paginated favorites.", nil)
	// Выполняем два запроса в одной "виртуальной" транзакции для консистентности.
	// Использование `tx.Begin` здесь не обязательно, но это хорошая практика.
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		repoLogger.Error(ctx, "Failed to begin transaction", err, nil)
		return nil, fmt.Errorf("%w: %v", outgoingport.ErrDatabaseAccess, err)
	}
	defer tx.Rollback(ctx)

	// 1. Запрос на общее количество
	var totalCount int64
	countQuery := "SELECT COUNT(*) FROM user_favorites WHERE user_id = $1"
	if err := tx.QueryRow(ctx, countQuery, userID).Scan(&totalCount); err != nil {
		repoLogger.Error(ctx, "Failed to count favorites", err, outgoingport.Fields{"query": countQuery})
		return nil, fmt.Errorf("%w: %v", outgoingport.ErrDatabaseAccess, err)
	}
	repoLogger.Debug(ctx, "Total favorites for user", outgoingport.Fields{"total_count": totalCount})

	// Если избранных нет, сразу возвращаем результат
	if totalCount == 0 {
		return &entity.FavoritesIdsPage{
			MasterObjectIDs: []uuid.UUID{},
			TotalCount:      0,
			CurrentPage:     offset/limit + 1,
			ItemsPerPage:    limit,
		}, nil
	}

	// 2. Запрос на получение ID для текущей страницы
	// Сортируем по `created_at DESC`, чтобы новые были первыми.
	dataQuery := "SELECT master_object_id FROM user_favorites WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3"
	rows, err := tx.Query(ctx, dataQuery, userID, limit, offset)
	if err != nil {
		repoLogger.Error(ctx, "Failed to query favorite IDs", err, outgoingport.Fields{"query": dataQuery})
		return nil, fmt.Errorf("%w: %v", outgoingport.ErrDatabaseAccess, err)
	}
	defer rows.Close()

	ids := make([]uuid.UUID, 0, limit)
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

	// Если все прошло успешно, коммитим транзакцию
	if err := tx.Commit(ctx); err != nil {
		repoLogger.Error(ctx, "Failed to commit transaction", err, nil)
		return nil, fmt.Errorf("%w: %v", outgoingport.ErrDatabaseAccess, err)
	}

	repoLogger.Debug(ctx, "Successfully found paginated favorites.", outgoingport.Fields{"found_on_page": len(ids)})
	return &entity.FavoritesIdsPage{
		MasterObjectIDs: ids,
		TotalCount:      totalCount,
		CurrentPage:     offset/limit + 1, // Показываем, на какой странице мы находимся
		ItemsPerPage:    limit,            // И с какими параметрами
	}, nil
}
