package outgoingport

import (
	"context"
	"favorites-service-refactor/internal/domain/entity"

	"github.com/google/uuid"
)

type StorageClient interface {
	GetObjectsByMasterIDs(ctx context.Context, masterIDs []uuid.UUID) ([]entity.ListingCard, error)
}