package outgoingport

import (
	"context"
	"storage-service-refactor/internal/adapters/incomingport"

	"github.com/google/uuid"
)

type FavoritesRepository interface {
	GetBestListingsByMasterIDs(ctx context.Context, masterIDs []uuid.UUID) ([]incomingport.SearchItem, error)
}