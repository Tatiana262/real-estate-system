package outgoingport

import (
	"context"
	"storage-service-refactor/internal/adapters/incomingport"
	"storage-service-refactor/internal/domain/valueobject"

	"github.com/google/uuid"
)

type ActualizationRepository interface {
	// Получает список по статусу, сортируя от старых к новым
	GetListingsByStatus(ctx context.Context, status valueobject.Status, limit int,
		category, location, source string) ([]incomingport.ActualizationListing, error)
	
	// Получает все ссылки одного кластера
	GetListingsByMasterID(ctx context.Context, masterID uuid.UUID) ([]incomingport.ActualizationListing, error)
}