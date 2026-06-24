package incomingport

import (
	"context"

	"task-service-refactor/internal/domain/aggregate"

	"github.com/google/uuid"
)

type GetTaskStatusProcessor interface {
	GetTaskStatus(ctx context.Context, id uuid.UUID) (*aggregate.Task, error)
}
