package incomingport

import (
	"context"

	"github.com/google/uuid"
)

type GetCountProcessor interface {
	GetCount(ctx context.Context, userID uuid.UUID) (uint64, error)
}
