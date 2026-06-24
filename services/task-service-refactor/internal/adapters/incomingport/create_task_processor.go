package incomingport

import (
	"context"

	"github.com/google/uuid"
)

type CreateTaskProcessor interface {
	CreateTask(ctx context.Context, id uuid.UUID, campaignID *uuid.UUID, targetID *uuid.UUID,
		origin string, userId uuid.UUID) error
}
