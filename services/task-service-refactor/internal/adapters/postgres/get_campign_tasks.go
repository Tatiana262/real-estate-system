package postgresadapter

import (
	"context"
	"fmt"

	"task-service-refactor/internal/domain/aggregate"
	"task-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)


func (r *TaskRepository) GetByCampaignID(ctx context.Context, campaignID uuid.UUID) ([]*aggregate.Task, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	query := `
		SELECT 
			id, campaign_id, target_entity_id, origin, status, 
			expected_items, items_new, items_updated, items_pinged, items_errors,
			created_at, updated_at, finished_at, user_id
		FROM tasks 
		WHERE campaign_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.dbPool.Query(ctx, query, campaignID)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to query tasks by campaign id: %v", outgoingport.ErrDatabaseAccess, err)
	}
	defer rows.Close()

	var tasks []*aggregate.Task
	for rows.Next() {
		task, err := r.scanRowToDomain(rows)
		if err != nil {
			return nil, fmt.Errorf("%w: failed to scan task: %v", outgoingport.ErrDataUnprocessable, err)
		}
		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: error iterating over task rows: %v", outgoingport.ErrDatabaseAccess, err)
	}

	return tasks, nil
}
