package outgoingport

import (
	"context"

	"github.com/google/uuid"
)

// TaskTracker — это интерфейс для синхронного HTTP-клиента к task-service
type TaskClient interface {
	// RegisterTask делает POST /api/v1/tasks и возвращает global_task_id
	RegisterTask(ctx context.Context, userID uuid.UUID, campaignID *uuid.UUID, targetObjet *uuid.UUID, isManual bool) (uuid.UUID, error)
	RecordTaskFailure(ctx context.Context, userID uuid.UUID, taskID uuid.UUID) error
}
