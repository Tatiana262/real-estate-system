package outgoingport

import (
	"context"
	"datalake-service/internal/domain/aggregate"
	"datalake-service/internal/domain/entity"
	"datalake-service/internal/domain/valueobject"
)


type Repositorier interface {
	// 1. Мапу с валидными версиями
	// 2. Слайс AdID, для которых в БД нашлись некорректные данные
	// 3. Глобальную ошибку (если упала вся база)
	FindLatestVersions(ctx context.Context, ids []valueobject.AdID) (
		validVersions map[valueobject.AdID]*entity.ListingVersion,
		corruptAdIDs []valueobject.AdID,
		err error,
	)
	BulkUpsert(ctx context.Context, inserts []*aggregate.Listing) error
}