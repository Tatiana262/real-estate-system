package outgoingport

import (
	"context"
	"favorites-service-refactor/internal/domain/entity"

	"github.com/google/uuid"
)

type FavoritesRepository interface {
	Add(ctx context.Context, userID, masterObjectID uuid.UUID) error
	Remove(ctx context.Context, userID, masterObjectID uuid.UUID) error
	GetPaginatedIdsByUser(ctx context.Context, userID uuid.UUID, limit, offset int) (*entity.FavoritesIdsPage, error)
	GetFavoritesIdsByUser(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error)
	GetFavoritesCount(ctx context.Context, userID uuid.UUID) (uint64, error)
}
