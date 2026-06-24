package outgoingport

import (
	"context"

	"github.com/google/uuid"
)

type DeletionPublisher interface {
	PublishDeletionCommand(ctx context.Context, campID uuid.UUID) error
}
