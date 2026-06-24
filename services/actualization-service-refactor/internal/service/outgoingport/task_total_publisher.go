package outgoingport

import (
	"context"

	"github.com/google/uuid"
)

type TaskTotalPublisher interface {
	PublishTotal(ctx context.Context, taskID uuid.UUID, total int) error
}