package postgresadapter

import (
	"context"
	"fmt"

	"task-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

func (r *TaskRepository) DeleteById(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	query := `
		DELETE FROM tasks WHERE id=$1
	`

	tag, err := r.dbPool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("%w: failed to delete task by id: %v", outgoingport.ErrDatabaseAccess, err)
	}

	if tag.RowsAffected() == 0 {
		return outgoingport.ErrNotFound
	}

	return nil
}
