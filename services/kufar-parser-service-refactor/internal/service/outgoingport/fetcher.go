package outgoingport

import (
	"context"
	"kufar-parser-service-refactor/internal/domain/entity"
	"kufar-parser-service-refactor/internal/domain/valueobject"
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
	FetchDetails(ctx context.Context, adId int64) (*entity.RawListing, error)
}