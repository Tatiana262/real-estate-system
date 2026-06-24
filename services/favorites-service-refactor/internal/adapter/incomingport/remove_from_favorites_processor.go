package incomingport

import (
	"context"

	"github.com/google/uuid"
)

type RemoveFromFavoritesProcessor interface {
	Remove(ctx context.Context, userID, objectID uuid.UUID) error
}
