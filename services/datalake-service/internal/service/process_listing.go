package service

import (
	"context"
	"fmt"

	"datalake-service/internal/adapters/incomingport"
	"datalake-service/internal/contextkeys"
	"datalake-service/internal/domain/aggregate"
	"datalake-service/internal/domain/valueobject"
	"datalake-service/internal/service/outgoingport"
)

type ProcessListingService struct {
	repo      outgoingport.Repositorier
	publisher outgoingport.NormalizationTaskPublisher
}

func NewProcessListingService(
	repo outgoingport.Repositorier,
	publisher outgoingport.NormalizationTaskPublisher,
) *ProcessListingService {
	return &ProcessListingService{
		repo:      repo,
		publisher: publisher,
	}
}

func (s *ProcessListingService) ProcessBatch(ctx context.Context, items []incomingport.BatchItem) incomingport.BatchResult {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"service": "ProcessListingService",
		"method": "ProcessBatch",
	})
	result := incomingport.BatchResult{
		ItemErrors: make(map[uint64]error),
	}

	uniqueAds := make(map[valueobject.AdID]incomingport.BatchItem)
	adIDToMessageID := make(map[valueobject.AdID]uint64)

	for _, item := range items {
		itemLogger := logger.WithFields(outgoingport.Fields{
			"trace_id": item.TraceID,
			"msg_id": item.MessageID,
		})
		adID, err := valueobject.NewAdID(item.Source, item.AdID)
		if err != nil {
			itemLogger.Error(ctx, "Ad id creation failed", err,nil)
			result.ItemErrors[item.MessageID] = err
			continue
		}

		// Оставляем только самое последнее сообщение для данного ID в рамках батча
		uniqueAds[adID] = item
		adIDToMessageID[adID] = item.MessageID
	}

	if len(uniqueAds) == 0 {
		return result
	}

	// 2. Получаем последние версии из БД
	var requiredAdIDs []valueobject.AdID
	for adID := range uniqueAds {
		requiredAdIDs = append(requiredAdIDs, adID)
	}

	latestVersionsMap, corruptAdIDs, err := s.repo.FindLatestVersions(ctx, requiredAdIDs)
	if err != nil {
		logger.Error(ctx, "Failed to fetch latest versions from DB", err, nil)
		result.BatchError = err
		return result
	}

	for _, corruptAdID := range corruptAdIDs {
		// Находим исходное сообщение, которое вызвало эту проблему
		if originalMessageID, ok := adIDToMessageID[corruptAdID]; ok {
			logger.Warn(ctx, "Corrupt data from db", outgoingport.Fields{
				"ad_id": corruptAdID.SourceAdID,
				"ad_source": corruptAdID.Source,
			})
			result.ItemErrors[originalMessageID] = outgoingport.ErrCorruptDataInDB
			delete(uniqueAds, corruptAdID)
		}
	}

	var listings []*aggregate.Listing
	var tasksForML []valueobject.NormalizationTask // Ваш DTO для паблишера

	// 3. Работа с ДОМЕНОМ (Бизнес-логика)
	for adID, item := range uniqueAds {
		itemLogger := logger.WithFields(outgoingport.Fields{
			"trace_id": item.TraceID,
			"ad_id": adID.SourceAdID,
			"ad_source": adID.Source,
		})

		status, err := valueobject.NewStatus(item.Status)
		if err != nil {
			itemLogger.Error(ctx, "Failed to create status", err, nil)
			result.ItemErrors[item.MessageID] = err
			continue
		}

		// Восстанавливаем агрегат из истории БД (latest может быть nil)
		latestVer, exists := latestVersionsMap[adID]

		var listing *aggregate.Listing
		if exists {
			listing = aggregate.RestoreListing(adID, latestVer)
		} else {
			listing = aggregate.NewListing(adID)
		}

		var strategy valueobject.ProcessingStrategy

		if item.Payload == nil {
			strategy = listing.RecordStatusChange(item.ParsedAt, status)
		} else {
			// Это полноценное объявление от парсера ленты
			rawData, err := valueobject.NewRawData(item.Payload)
			if err != nil {
				itemLogger.Error(ctx, "Failed to create raw data", err, nil)
				result.ItemErrors[item.MessageID] = err
				continue
			}
			strategy = listing.DefineProcessingStrategy(item.Category, item.ParsedAt, rawData, status)
		}

		if strategy == valueobject.StrategyDrop {
			itemLogger.Info(ctx, "Message dropped by domain policy (unknown archived ad)", nil)
			continue
		}

		listings = append(listings, listing)

		itemLogger.Info(ctx, "Defined strategy", outgoingport.Fields{
			"strategy": strategy,
		})
		
			
		task := valueobject.NewNormalizationTask(item.TraceID, item.TaskID, adID, strategy, item.ParsedAt, 
			listing.LatestVersion().RawData().GetPayload(), item.Status, listing.LatestVersion().Category())
		tasksForML = append(tasksForML, task)
	}

	if len(listings) == 0 {
		return result
	}

	// 4. Сохраняем в БД (Bulk Write)
	if err := s.repo.BulkUpsert(ctx, listings); err != nil {
		logger.Error(ctx, "Failed to bulk insert listings", err, nil)
		result.BatchError = err
		return result
	}

	// 5. Отправляем в ML-очередь (RabbitMQ Publisher)
	// Отправляем ТОЛЬКО ПОСЛЕ успешного коммита в базу
	for _, task := range tasksForML {
		if err := s.publisher.Publish(ctx, task); err != nil {
			logger.Error(ctx, "Failed to publish to ML queue", err, outgoingport.Fields{
				"ad_id": task.AdID.String(),
				"trace_id": task.TraceID,
			})
			result.BatchError = fmt.Errorf("%w: %v", outgoingport.ErrQueuePublishFailure, err)
			return result
		}
	}

	return result
}
