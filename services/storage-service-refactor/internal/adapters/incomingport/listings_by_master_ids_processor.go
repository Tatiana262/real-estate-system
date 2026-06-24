package incomingport

import (
	"context"

	"github.com/google/uuid"
)


type ListingsByMasterIdsProcessor interface {
	GetListingsByMasterIDs(ctx context.Context, req []uuid.UUID) ([]SearchItem, error)
}
