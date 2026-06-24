package incomingport

import (
	"context"

	"github.com/google/uuid"
)

type GetUserFavoritesIdsProcessor interface {
	GetIds(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error)
}
