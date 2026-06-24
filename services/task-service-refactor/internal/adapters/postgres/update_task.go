package postgresadapter

import (
	"context"
	"fmt"

	"task-service-refactor/internal/domain/aggregate"
	"task-service-refactor/internal/service/outgoingport"
)

// Update обновляет статус и прогресс задачи
func (r *TaskRepository) Update(ctx context.Context, task *aggregate.Task) error {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	query := `
		UPDATE tasks SET 
			status = $1, 
			expected_items = $2, 
			items_new = $3, 
			items_updated = $4, 
			items_pinged = $5, 
			items_errors = $6,
			updated_at = $7, 
			finished_at = $8
		WHERE id = $9
	`

	progress := task.Progress()

	tag, err := r.dbPool.Exec(ctx, query,
		task.Status().String(),
		progress.Expected,
		progress.New,
		progress.Updated,
		progress.Pinged,
		progress.Errors,
		task.UpdatedAt(),
		task.FinishedAt(),
		task.ID(),
	)
	if err != nil {
		return fmt.Errorf("%w: failed to update task: %v", outgoingport.ErrDatabaseAccess, err)
	}

	if tag.RowsAffected() == 0 {
		return outgoingport.ErrNotFound
	}
	
	return nil
}
