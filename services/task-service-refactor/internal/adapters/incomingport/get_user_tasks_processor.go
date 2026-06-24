package incomingport

import (
	"context"

	"task-service-refactor/internal/domain/aggregate"

	"github.com/google/uuid"
)

type GetUserTasksProcessor interface {
	GetUserTasks(ctx context.Context, userId uuid.UUID) ([]*aggregate.Task, error)
}
