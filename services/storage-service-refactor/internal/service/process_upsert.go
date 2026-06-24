package service

import (
	"context"
	"fmt"

	"storage-service-refactor/internal/adapters/incomingport"
	"storage-service-refactor/internal/contextkeys"
	"storage-service-refactor/internal/domain/aggregate"
	"storage-service-refactor/internal/domain/domainservice"
	"storage-service-refactor/internal/domain/valueobject"

	"storage-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

type ProcessUpsertService struct {
	geoProvider       outgoingport.GeoProvider
	clusterMatcher    *domainservice.ClusterMatcher
	repo              outgoingport.StorageRepository
	progressPublisher outgoingport.TaskProgressPublisher
}

func NewProcessUpsertService(
	geo outgoingport.GeoProvider,
	matcher *domainservice.ClusterMatcher,
	repo outgoingport.StorageRepository,
	progressPublisher outgoingport.TaskProgressPublisher,
) *ProcessUpsertService {
	return &ProcessUpsertService{
		geoProvider:       geo,
		clusterMatcher:    matcher,
		repo:              repo,
		progressPublisher: progressPublisher,
	}
}

func (s *ProcessUpsertService) ProcessBatch(ctx context.Context, items []incomingport.UpsertBatchItem) incomingport.BatchResult {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"service": "ProcessUpsertService",
		"method":  "ProcessBatch",
	})

	// Ключ: TaskID, Значение: Сводка
	taskMetrics := make(map[uuid.UUID]*valueobject.TaskProgress)
	getMetrics := func(tID uuid.UUID) *valueobject.TaskProgress {
		if m, exists := taskMetrics[tID]; exists {
			return m
		}
		m := &valueobject.TaskProgress{
			TaskID: tID,
		}
		taskMetrics[tID] = m
		return m
	}

	result := incomingport.BatchResult{
		ItemErrors: make(map[uint64]error),
	}

	modifiedClusters := make(map[uuid.UUID]*aggregate.PropertyCluster)
	clusterToMessages := make(map[uuid.UUID][]uint64)

	for _, item := range items {
		m := getMetrics(item.TaskID)
		m.TraceID = item.TraceID

		itemLogger := logger.WithFields(outgoingport.Fields{
			"trace_id": item.TraceID,
			"msg_id":   item.MessageID,
		})

		// 1. МАППИНГ И ВАЛИДАЦИЯ ДОМЕНА
		pub, err := mapItemToDomain(item)
		if err != nil {
			itemLogger.Error(ctx, "Domain validation failed", err, nil)
			result.ItemErrors[item.MessageID] = err
			m.Failed++
			continue
		}

		// 2. ОБОГАЩЕНИЕ ГЕОДАННЫМИ (PostGIS OSM)
		osmAddr, err := s.geoProvider.GetAddressByCoordinates(ctx, pub.Location)
		if err != nil {
			itemLogger.Error(ctx, "Failed to get OSM address", err, nil)
			result.ItemErrors[item.MessageID] = fmt.Errorf("failed to determine region: %w", err)
			m.Failed++
			continue 
		} 

		pub.SetOSMAddress(osmAddr)

		targetCluster := s.clusterMatcher.IsMatchInMemory(pub, modifiedClusters)

		if targetCluster == nil {
			dbCluster, err := s.clusterMatcher.FindOrCreateMatch(ctx, pub)
			if err != nil {
				itemLogger.Error(ctx, "DB lookup failed", err, nil)
				result.ItemErrors[item.MessageID] = err
				m.Failed++
				continue
			}

			if cachedCluster, exists := modifiedClusters[dbCluster.ID]; exists {
				targetCluster = cachedCluster // Берем уже измененный в памяти объект
			} else {
				targetCluster = dbCluster // Это первый раз, когда мы встретили этот кластер
			}
		}

		targetCluster.UpsertPublication(pub)

		switch pub.CurrentMutation {
		case valueobject.MutationNew:
			m.SavedNew++
		case valueobject.MutationUpdate:
			m.SavedUpdates++
		}

		modifiedClusters[targetCluster.ID] = targetCluster
		clusterToMessages[targetCluster.ID] = append(clusterToMessages[targetCluster.ID], item.MessageID)
	}

	if len(modifiedClusters) == 0 {
		return result
	}

	// Превращаем мапу в плоский слайс
	var clustersToSave []*aggregate.PropertyCluster
	for _, cluster := range modifiedClusters {
		clustersToSave = append(clustersToSave, cluster)
	}

	failedClustersMap := s.repo.BulkSaveClusters(ctx, clustersToSave)

	var historyToSave []outgoingport.PriceHistoryRecord
	for _, cluster := range clustersToSave {
		// Если кластер упал в базе
		if dbErr, failed := failedClustersMap[cluster.ID]; failed {

			for _, msgID := range clusterToMessages[cluster.ID] {
				logger.Error(ctx, "Failed to save cluster", dbErr, outgoingport.Fields{
					"cluster_id": cluster.ID,
				})
				result.ItemErrors[msgID] = dbErr
			}

			for _, pub := range cluster.GetPublications() {
				// Мы работаем только с теми публикациями, которые были изменены
				// в этом батче (у них есть TaskID, у восстановленных из БД - нет).
				if pub.TaskID != uuid.Nil {
					m := getMetrics(pub.TaskID)

					switch pub.CurrentMutation {
					case valueobject.MutationNew:
						m.SavedNew--
					case valueobject.MutationUpdate:
						m.SavedUpdates--
					}
					m.Failed++
				}
			}

			continue
		}

		// Если кластер сохранился УСПЕШНО, проверяем, нужно ли писать историю цен
		if cluster.HasPriceChanged() {
			historyToSave = append(historyToSave, outgoingport.PriceHistoryRecord{
				MasterID: cluster.ID,
				Price:    cluster.BestPrice,
			})
		}
	}

	// Сохраняем историю цен (Тоже батчем)
	if len(historyToSave) > 0 {
		if err := s.repo.BulkInsertPriceHistory(ctx, historyToSave); err != nil {
			logger.Error(ctx, "Failed to insert price history", err, nil)
			// Не фейлим весь батч из-за истории. Главные данные сохранены!
		}
	}

	for _, m := range taskMetrics {
		if m.SavedNew == 0 && m.SavedUpdates == 0 && m.Pings == 0 && m.Failed == 0 {
			continue
		}

		if err := s.progressPublisher.PublishProgress(ctx, *m); err != nil {
			logger.Error(ctx, "failed to publish progress", err, nil)
			// result.BatchError = fmt.Errorf("%w: %v", outgoingport.ErrQueuePublishFailure, err) //?
			// return result
		}
	}

	return result
}
