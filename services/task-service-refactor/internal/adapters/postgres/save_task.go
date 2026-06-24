package postgresadapter

import (
	"context"
	"fmt"

	"task-service-refactor/internal/domain/aggregate"
	"task-service-refactor/internal/service/outgoingport"
)

// Save сохраняет новую задачу
func (r *TaskRepository) Save(ctx context.Context, task *aggregate.Task) error {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	query := `
		INSERT INTO tasks (
			id, campaign_id, target_entity_id, origin, status, 
			expected_items, items_new, items_updated, items_pinged, items_errors,
			created_at, updated_at, finished_at, user_id
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
		)
	`

	progress := task.Progress()

	_, err := r.dbPool.Exec(ctx, query,
		task.ID(),
		task.CampaignID(),      // pgx автоматически запишет NULL, если указатель nil
		task.TargetEntityID(),  // pgx автоматически запишет NULL, если указатель nil
		task.Origin().String(), 
		task.Status().String(),
		progress.Expected,
		progress.New,
		progress.Updated,
		progress.Pinged,
		progress.Errors,
		task.CreatedAt(),
		task.UpdatedAt(),
		task.FinishedAt(), // pgx автоматически запишет NULL, если указатель nil
		task.UserID(),
	)
	if err != nil {
		return fmt.Errorf("%w: failed to save task: %v", outgoingport.ErrDatabaseAccess, err)
	}
	return nil
}
