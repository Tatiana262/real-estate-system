package incomingport

import (
	"context"

	"github.com/google/uuid"
)

type ActualizeObjectProcessor interface {
	ActualizeObject(ctx context.Context, userID uuid.UUID, objectID uuid.UUID) (*uuid.UUID, error)
}
