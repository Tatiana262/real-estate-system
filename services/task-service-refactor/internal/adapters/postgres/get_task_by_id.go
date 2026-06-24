package postgresadapter

import (
	"context"
	"errors"
	"fmt"

	"task-service-refactor/internal/domain/aggregate"
	"task-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// GetByID получает задачу по UUID
func (r *TaskRepository) GetByID(ctx context.Context, id uuid.UUID) (*aggregate.Task, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	query := `
		SELECT 
			id, campaign_id, target_entity_id, origin, status, 
			expected_items, items_new, items_updated, items_pinged, items_errors,
			created_at, updated_at, finished_at, user_id
		FROM tasks 
		WHERE id = $1
	`

	row := r.dbPool.QueryRow(ctx, query, id)
	task, err := r.scanRowToDomain(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Рекомендуется возвращать вашу доменную ошибку errorsx.ErrNotFound
			return nil, outgoingport.ErrNotFound
		}
		return nil, fmt.Errorf("%w: failed to get task: %v", outgoingport.ErrDatabaseAccess, err)
	}

	return task, nil
}
