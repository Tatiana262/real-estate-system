package postgresadapter

import (
	"context"
	"fmt"
	"task-service-refactor/internal/domain/aggregate"
	"task-service-refactor/internal/service/outgoingport"
	"time"
)

func (r *TaskRepository) FindStaleTasks(ctx context.Context, threshold time.Time) ([]*aggregate.Task, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	query := `
		SELECT 
			id, campaign_id, target_entity_id, origin, status, 
			expected_items, items_new, items_updated, items_pinged, items_errors,
			created_at, updated_at, finished_at, user_id
		FROM tasks
		WHERE status IN ('RUNNING', 'PENDING') AND updated_at < $1
		FOR UPDATE SKIP LOCKED
	`

	rows, err := r.dbPool.Query(ctx, query, threshold)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to query stale tasks: %v", outgoingport.ErrDatabaseAccess, err)
	}
	defer rows.Close()

	var tasks []*aggregate.Task
	for rows.Next() {
		task, err := r.scanRowToDomain(rows)
		if err != nil {
			return nil, fmt.Errorf("%w: failed to scan stale task: %v", outgoingport.ErrDataUnprocessable, err)
		}
		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: error iterating over stale task rows: %v", outgoingport.ErrDatabaseAccess, err)
	}

	return tasks, nil
}