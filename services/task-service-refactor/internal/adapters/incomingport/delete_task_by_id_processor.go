package incomingport

import (
	"context"

	"github.com/google/uuid"
)

type DeleteTaskByIdProcessor interface {
	DeleteTaskById(ctx context.Context, id uuid.UUID, userId uuid.UUID) error
}
