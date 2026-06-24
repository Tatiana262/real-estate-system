package incomingport

import (
	"context"

	"favorites-service-refactor/internal/domain/entity"

	"github.com/google/uuid"
)

type GetUserFavoritesProcessor interface {
	GetFavorites(ctx context.Context, userID uuid.UUID, limit, offset int) (*entity.ListingCardsPage, error)
}
