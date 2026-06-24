package domainservice

import (
	"context"
	"math"

	"storage-service-refactor/internal/domain/aggregate"
	"storage-service-refactor/internal/domain/entity"
	"storage-service-refactor/internal/domain/valueobject"
	"storage-service-refactor/internal/service/outgoingport"
)

// https://re.kufar.by/vi/brest/kupit/kvartiru/1014026986
// https://re.kufar.by/vi/brest/kupit/kvartiru/1013728524

// Константы для ML-метрик
const (
	MaxCosineDistance = 0.3 // Порог для вектора (настраивается дата-саентистами)
	MaxNeighbors      = 5   // Сколько кандидатов проверять жесткой логикой
	priceDifferenceThresholdPercent = 0.15
	maxDuplicateDistanceMeters = 1000
)

// ClusterMatcher - доменная служба для дедупликации
type ClusterMatcher struct {
	repo outgoingport.VectorRepository
}

func NewClusterMatcher(repo outgoingport.VectorRepository) *ClusterMatcher {
	return &ClusterMatcher{repo: repo}
}

// FindOrCreateMatch находит существующий кластер для публикации или создает новый
func (s *ClusterMatcher) FindOrCreateMatch(ctx context.Context, pub *entity.AdPublication) (*aggregate.PropertyCluster, error) {
	existingCluster, err := s.repo.FindClusterBySourceID(ctx, pub.Category, pub.SourceID)
	if err != nil {
		return nil, err // Ошибка БД
	}
	if existingCluster != nil {
		return existingCluster, nil
	}

	if !pub.IsComparable() {
		return aggregate.NewPropertyCluster(), nil
	}

	candidates, err := s.repo.FindNearestClusters(ctx, pub.Category, pub.Embedding, MaxNeighbors, MaxCosineDistance)
	if err != nil {
		return nil, err
	}

	for _, candidateCluster := range candidates {

		referencePub := candidateCluster.GetReferencePublicationFor(pub.SourceID.Source)
		if referencePub == nil {
			continue
		}

		if s.isStrictMatch(pub, referencePub) {
			return candidateCluster, nil
		}
	}

	return aggregate.NewPropertyCluster(), nil
}

// isStrictMatch - приватный метод для жесткой сверки (Защита от ошибок нейросети)
func (s *ClusterMatcher) isStrictMatch(a, b *entity.AdPublication) bool {
	// 1. Категория должна совпадать 100% (квартира не может быть дублем дома)
	if a.Category != b.Category {
		return false
	}

	if a.DealType != b.DealType {
		return false
	}

	dist := calculateDistance(a.Location, b.Location)
	if dist > maxDuplicateDistanceMeters {
		return false 
	}

	// 2. Если у обоих есть OSMAddress, сверяем локацию (микрорайон должен совпадать)
	if a.OSMAddress.RegionSysName != b.OSMAddress.RegionSysName {
		return false
	}
	if a.OSMAddress.District != nil && b.OSMAddress.District != nil && *a.OSMAddress.District != *b.OSMAddress.District {
		return false
	}
	if a.OSMAddress.Locality != nil && b.OSMAddress.Locality != nil && *a.OSMAddress.Locality != *b.OSMAddress.Locality {
		return false
	}
	if a.OSMAddress.Subdistrict != nil && b.OSMAddress.Subdistrict != nil && *a.OSMAddress.Subdistrict != *b.OSMAddress.Subdistrict {
		return false
	}
	// if a.OSMAddress.Microdistrict != nil && b.OSMAddress.Microdistrict != nil && *a.OSMAddress.Microdistrict != *b.OSMAddress.Microdistrict{
	// 	return false
	// }

	if !s.isPriceSimilar(a.Price, b.Price) {
		return false
	}

	if a.Attributes != nil && b.Attributes != nil {
		if !a.Attributes.IsStrictMatchWith(b.Attributes) {
			return false
		}
	}

	return true
}


func (s *ClusterMatcher) isPriceSimilar(priceA, priceB valueobject.PriceInfo) bool {
	// 1. Если хотя бы одна цена договорная (0) - пропускаем проверку (доверяем вектору)
	if priceA.USD <= 0 || priceB.USD <= 0 {
		return true
	}

	// 2. Если типы цен РАЗНЫЕ (одна за всё, другая за метр или за человека)
	// Мы не можем их математически сравнить! Считаем, что цена не является 
	// блокирующим фактором, и пропускаем проверку (доверяем площадям и вектору).
	if priceA.Type != priceB.Type {
		return true 
	}

	// 3. Теперь мы уверены, что обе цены реальные и обе одного типа (например, за всё).
	// Сравниваем их математически.
	diff := math.Abs(priceA.USD - priceB.USD)
	maxPrice := math.Max(priceA.USD, priceB.USD)

	allowedError := maxPrice * priceDifferenceThresholdPercent

	return diff <= allowedError
}


func calculateDistance(a, b valueobject.Coordinate) float64 {
	const EarthRadius = 6371000.0 // Радиус Земли в метрах

	// Переводим градусы в радианы
	lat1 := a.Latitude * math.Pi / 180
	lat2 := b.Latitude * math.Pi / 180
	lon1 := a.Longitude * math.Pi / 180
	lon2 := b.Longitude * math.Pi / 180

	dLat := lat2 - lat1
	dLon := lon2 - lon1

	// Формула плоской поверхности (очень быстрая математика)
	x := dLon * math.Cos((lat1+lat2)/2)
	y := dLat

	return math.Sqrt(x*x+y*y) * EarthRadius
}