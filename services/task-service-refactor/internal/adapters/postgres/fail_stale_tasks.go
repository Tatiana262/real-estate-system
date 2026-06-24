package postgresadapter

// import (
// 	"context"
// 	"fmt"
// 	"time"

// 	"task-service-refactor/internal/domain/aggregate"
// 	"task-service-refactor/internal/service/outgoingport"
// )

// func (r *TaskRepository) FailStaleTasks(ctx context.Context, threshold time.Time) ([]*aggregate.Task, error) {
// 	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
// 	defer cancel()

// 	query := `
// 		UPDATE tasks
// 		SET status = 'FAILED', 
// 		    finished_at = NOW(), 
// 		    updated_at = NOW()
// 		WHERE status IN ('RUNNING', 'PENDING') AND updated_at < $1
// 		RETURNING 
// 			id, campaign_id, target_entity_id, origin, status, 
// 			expected_items, items_new, items_updated, items_pinged, items_errors,
// 			created_at, updated_at, finished_at, user_id
// 	`

// 	rows, err := r.dbPool.Query(ctx, query, threshold)
// 	if err != nil {
// 		return nil, fmt.Errorf("%w: failed to execute stale tasks update: %v", outgoingport.ErrDatabaseAccess, err)
// 	}
// 	defer rows.Close()

// 	var tasks []*aggregate.Task
// 	for rows.Next() {
// 		task, err := r.scanRowToDomain(rows)
// 		if err != nil {
// 			return nil, fmt.Errorf("%w: failed to scan failed task: %v", outgoingport.ErrDataUnprocessable, err)
// 		}
// 		tasks = append(tasks, task)
// 	}

// 	if err := rows.Err(); err != nil {
// 		return nil, fmt.Errorf("%w: error iterating over task rows: %v", outgoingport.ErrDatabaseAccess, err)
// 	}

// 	return tasks, nil
// }
