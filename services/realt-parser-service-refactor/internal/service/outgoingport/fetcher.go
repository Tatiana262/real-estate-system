package outgoingport

import (
	"context"
	"realt-parser-service-refactor/internal/domain/entity"
	"realt-parser-service-refactor/internal/domain/valueobject"
)

type FetchHandler func(link valueobject.LinkInfo) (bool, error)

type Fetcher interface {
	FetchSingleSourceLinks(
		ctx context.Context,
		category valueobject.Category,
		location valueobject.Location,
		sourceType valueobject.SourceType,
		handle FetchHandler, 
	) error
	FetchDetails(ctx context.Context, adURL string, adId int64) (*entity.RawListing, error)
}