package incomingport

import (
	"context"

	"github.com/google/uuid"
)

type AddToFavoritesProcessor interface {
	Add(ctx context.Context, userID, objectID uuid.UUID) error
}
