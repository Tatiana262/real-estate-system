package incomingport

import (
	"context"

	"github.com/google/uuid"
)

type LinkProcessor interface {
	Fetch(ctx context.Context, adId int64, taskId uuid.UUID) error
}
