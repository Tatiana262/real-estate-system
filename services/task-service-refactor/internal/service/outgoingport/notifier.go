package outgoingport

import (
	"context"

	"task-service-refactor/internal/domain/aggregate"
)

type TaskNotifier interface {
	NotifyTaskUpdated(ctx context.Context, task *aggregate.Task)
}
