package postgresadapter

import (
	"context"
	"fmt"

	"task-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

func (r *TaskRepository) DeleteByCampaignId(ctx context.Context, campId uuid.UUID) (int64, error)  {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	query := `
		DELETE FROM tasks WHERE campaign_id=$1
	`

	tag, err := r.dbPool.Exec(ctx, query, campId)
	if err != nil {
		return 0, fmt.Errorf("%w: failed to delete tasks by campaign id: %v", outgoingport.ErrDatabaseAccess, err)
	}
	
	return tag.RowsAffected(), nil
}
