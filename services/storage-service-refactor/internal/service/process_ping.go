package service

import (
	"context"
	"fmt"

	"storage-service-refactor/internal/adapters/incomingport"
	"storage-service-refactor/internal/contextkeys"
	"storage-service-refactor/internal/domain/valueobject"
	"storage-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

type ProcessPingService struct {
	repo outgoingport.StorageRepository
	progressPublisher outgoingport.TaskProgressPublisher
}

func NewProcessPingService(repo outgoingport.StorageRepository,
	metricsPublisher outgoingport.TaskProgressPublisher) *ProcessPingService {
	return &ProcessPingService{
		repo: repo,
		progressPublisher: metricsPublisher,
	}
}

func (s *ProcessPingService) ProcessBatch(ctx context.Context, items []incomingport.PingBatchItem) incomingport.BatchResult {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"service": "ProcessPingService",
		"method": "ProcessBatch",
	})
	result := incomingport.BatchResult{
		ItemErrors: make(map[uint64]error),
	}

	// Кэш метрик по задачам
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


	var pings []valueobject.PingTask

	for _, item := range items {
		m := getMetrics(item.TaskID)
		m.TraceID = item.TraceID

		itemLogger := logger.WithFields(outgoingport.Fields{
			"trace_id": item.TraceID,
			"msg_id":   item.MessageID,
			"source": item.Source,
			"source_id": item.SourceAdID,
		})

		itemLogger.Info(ctx, "Processing item", nil)

		pingTask, err := valueobject.NewPingTask(item.SourceAdID, item.Source, item.ParsedAt, item.UpdatedAt)
		if err != nil {
			itemLogger.Error(ctx, "Domain validation failed", err, nil)
			result.ItemErrors[item.MessageID] = err
			m.Failed++
			continue
		}

		m.Pings++
		pings = append(pings, pingTask)
	}

	if len(pings) > 0 {
		if err := s.repo.BulkPing(ctx, pings); err != nil {
			logger.Error(ctx, "Failed to bulk ping", err, nil)
			result.BatchError = err

			// Откатываем ВСЕ метрики Pings в Failed
			for _, m := range taskMetrics {
				m.Failed += m.Pings
				m.Pings = 0
			}

		}
	}

	if result.BatchError == nil {
		for _, m := range taskMetrics {
			if m.SavedNew == 0 && m.SavedUpdates == 0 && m.Pings == 0 && m.Failed == 0 {
				continue
			}
	
			if err := s.progressPublisher.PublishProgress(ctx, *m); err != nil {
				logger.Error(ctx, "failed to publish progress", err, nil)
				result.BatchError = fmt.Errorf("%w: %v", outgoingport.ErrQueuePublishFailure, err) //?
				return result
			}
		}
	}
	

	return result
}
