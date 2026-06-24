package incomingport

import (
	"context"

	"github.com/google/uuid"
)

type UpdateSettingsProcessor interface {
	UpdateSettings(ctx context.Context, id uuid.UUID, newIntervalMinutes int, newBatchSize int, initiatorID uuid.UUID) error
}
