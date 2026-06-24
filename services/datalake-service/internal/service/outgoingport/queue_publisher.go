package outgoingport

import (
	"context"

	"datalake-service/internal/domain/valueobject"
)

type NormalizationTaskPublisher interface {
	Publish(ctx context.Context, task valueobject.NormalizationTask) error
}
