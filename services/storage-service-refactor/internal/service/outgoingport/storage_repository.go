package outgoingport

import (
	"context"
	"storage-service-refactor/internal/domain/aggregate"
	"storage-service-refactor/internal/domain/valueobject"

	"github.com/google/uuid"
)

type PriceHistoryRecord struct {
	MasterID uuid.UUID             // ID кластера (master_objects.id)
	Price    valueobject.PriceInfo // Новая минимальная цена (USD, BYN)
}

type StorageRepository interface {
	BulkSaveClusters(ctx context.Context, clusters []*aggregate.PropertyCluster) map[uuid.UUID]error
	BulkInsertPriceHistory(ctx context.Context, records []PriceHistoryRecord) error
	BulkPing(ctx context.Context, pings []valueobject.PingTask) error
}