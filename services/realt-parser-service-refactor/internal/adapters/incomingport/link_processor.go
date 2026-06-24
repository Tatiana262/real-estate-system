package incomingport

import (
	"context"

	"github.com/google/uuid"
)

type LinkProcessor interface {
	Fetch(ctx context.Context, adURL string, adId int64, taskId uuid.UUID) error
}
