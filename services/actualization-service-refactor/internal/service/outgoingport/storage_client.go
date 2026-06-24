package outgoingport

import (
	"context"

	"actualization-service-refactor/internal/domain/valueobject"

	"github.com/google/uuid"
)


type StorageClient interface {
	GetObjectsForActualization(ctx context.Context, strategy valueobject.Strategy, target valueobject.Target, limit int) ([]valueobject.StorageObject, error)
	GetObjectsById(ctx context.Context, id uuid.UUID) ([]valueobject.StorageObject, error)
}