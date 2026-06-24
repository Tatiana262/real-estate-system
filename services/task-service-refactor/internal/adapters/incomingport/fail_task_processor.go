package incomingport

import (
	"context"

	"github.com/google/uuid"
)

type FailTaskProcessor interface {
	FailTask(ctx context.Context, id uuid.UUID) error
}
