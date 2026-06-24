package outgoingport

import (
	"context"

	"realt-parser-service-refactor/internal/domain/valueobject"

	"github.com/google/uuid"
)

type Reporter interface {
	Report(ctx context.Context, taskID uuid.UUID, report valueobject.TaskReport) error
}
