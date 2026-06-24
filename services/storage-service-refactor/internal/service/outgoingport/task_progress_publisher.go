package outgoingport

import (
	"context"

	"storage-service-refactor/internal/domain/valueobject"
)

type TaskProgressPublisher interface {
	PublishProgress(ctx context.Context, progress valueobject.TaskProgress) error
}
