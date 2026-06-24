package outgoingport

import (
	"context"

	"kufar-parser-service-refactor/internal/domain/entity"
	"kufar-parser-service-refactor/internal/domain/valueobject"

	"github.com/google/uuid"
)

type LinkPublisher interface {
	PublishLink(ctx context.Context, link valueobject.LinkInfo, taskID uuid.UUID) error
}

type ListingPublisher interface {
	PublishListing(ctx context.Context, listing *entity.RawListing, taskID uuid.UUID) error
}
