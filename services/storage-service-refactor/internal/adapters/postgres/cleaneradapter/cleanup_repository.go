package cleaneradapter

import (
	"context"
	"fmt"
	"storage-service-refactor/internal/service/outgoingport"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const dbTimeout = 10 * time.Second

type CleanerAdapter struct {
	pool *pgxpool.Pool
}

func NewCleanerAdapter(dbPool *pgxpool.Pool) (*CleanerAdapter, error) {
	if dbPool == nil {
		return nil, fmt.Errorf("dbPool cannot be nil")
	}

	return &CleanerAdapter{pool: dbPool}, nil
}

// DeleteOldArchivedClusters удаляет мастера, все публикации которых в архиве дольше daysOld.
// Возвращает количество удаленных кластеров.
func (r *CleanerAdapter) DeleteOldArchivedClusters(ctx context.Context, retentionDays int) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()
	
	// 1. Вычисляем дату отсечения (например, 30 дней назад)
	cutoffDate := time.Now().AddDate(0, 0, -retentionDays)

	// 2. SQL запрос с каскадным удалением
	// Мы удаляем из master_objects те ID, которые соответствуют нашему условию
	query := `
		WITH old_clusters AS (
			SELECT master_object_id
			FROM general_properties
			GROUP BY master_object_id
			HAVING MAX(archived_at) < $1 
			   AND COUNT(archived_at) = COUNT(id) -- все записи должны иметь archived_at
		)
		DELETE FROM master_objects
		WHERE id IN (SELECT master_object_id FROM old_clusters);
	`

	cmdTag, err := r.pool.Exec(ctx, query, cutoffDate)
	if err != nil {
		return 0, fmt.Errorf("%w: failed to delete old archived clusters: %v", outgoingport.ErrDatabaseAccess, err)
	}

	return cmdTag.RowsAffected(), nil
}