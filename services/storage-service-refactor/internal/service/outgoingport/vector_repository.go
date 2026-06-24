package outgoingport

import (
	"context"
	"storage-service-refactor/internal/domain/aggregate"
	"storage-service-refactor/internal/domain/valueobject"
)

type VectorRepository interface {
	// FindNearestClusters ищет кластеры, в которых есть публикации с похожими эмбеддингами
	// limit - сколько ближайших соседей вернуть (например, 5)
	// maxDistance - порог отсечения (например, 0.05). Если расстояние больше, это не дубликат.
	FindNearestClusters(ctx context.Context, category valueobject.Category, embedding []float32, limit int, maxDistance float64) ([]*aggregate.PropertyCluster, error)
	
	// FindClusterBySourceID нужен для 100% точного поиска.
	// Если к нам пришло обновление цены на "kufar:123", мы не должны искать его вектором,
	// мы должны достать его кластер напрямую по SourceID!
	FindClusterBySourceID(ctx context.Context, category valueobject.Category, sourceID valueobject.AdID) (*aggregate.PropertyCluster, error)
}