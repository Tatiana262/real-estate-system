package incomingport

import (
	"context"

	"github.com/google/uuid"
)

type ManualRunProcessor interface {
	TriggerManualRun(ctx context.Context, id uuid.UUID, initiatorID uuid.UUID) error
}
