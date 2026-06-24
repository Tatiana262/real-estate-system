package listingconsumer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"real-estate-system/pkg/rabbitmq/rabbitmq_common"
	"real-estate-system/pkg/rabbitmq/rabbitmq_consumer"
	"time"

	"datalake-service/internal/adapters/incomingport"
	"datalake-service/internal/adapters/rabbitmq"
	"datalake-service/internal/contextkeys"
	"datalake-service/internal/domain/errorsx"
	"datalake-service/internal/service/outgoingport"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

const potentialShortTermErrorSleep = 30 * time.Second

type RabbitMQListingConsumerAdapter struct {
	consumer rabbitmq_consumer.Consumer
	svc      incomingport.ListingProcessor
	logger   outgoingport.LoggerPort
}

func NewRabbitMQListingConsumerAdapter(
	consumerCfg rabbitmq_consumer.ConsumerConfig,
	batchSize int,
	batchTimeout time.Duration,
	svc incomingport.ListingProcessor,
	logger outgoingport.LoggerPort,
	connManager *rabbitmq_common.ConnectionManager,
) (*RabbitMQListingConsumerAdapter, error) {
	adapter := &RabbitMQListingConsumerAdapter{
		svc:    svc,
		logger: logger,
	}

	pkgLogger := logger.WithFields(outgoingport.Fields{"component": "BatchConsumer", "consumer_tag": consumerCfg.ConsumerTag})
	consumerCfg.Logger = rabbitmq.NewPkgLoggerBridge(pkgLogger)

	consumer, err := rabbitmq_consumer.NewBatchConsumer(consumerCfg, adapter.batchMessageHandler, batchSize, batchTimeout, connManager)
	if err != nil {
		return nil, fmt.Errorf("failed to create RabbitMQ consumer for listings: %w", err)
	}
	adapter.consumer = consumer

	return adapter, nil
}

func (a *RabbitMQListingConsumerAdapter) batchMessageHandler(ctx context.Context, deliveries []amqp.Delivery) map[uint64]error {
	failedMap := make(map[uint64]error)

	batchTraceID := uuid.New().String()
	
	batchLogger := a.logger.WithFields(outgoingport.Fields{
		"batch_trace_id": batchTraceID,
		"batch_size":     len(deliveries),
	})
	ctx = contextkeys.ContextWithLogger(ctx, batchLogger)

	batchLogger.Debug(ctx, "Processing new batch", nil)

	var batchItems []incomingport.BatchItem
	// DTO parsing
	for _, d := range deliveries {
		traceID, ok := d.Headers["x-trace-id"].(string)
		if !ok || traceID == "" {
			traceID = uuid.New().String() // Фолбэк, если парсер забыл прислать
		}

		var dto ListingDTO // Ваша локальная структура для unmarshal
		if err := json.Unmarshal(d.Body, &dto); err != nil {
			// Ошибка парсинга - бракуем ТОЛЬКО это сообщение (сразу в DLX)
			batchLogger.Error(ctx, "invalid JSON", err, outgoingport.Fields{
				"trace_id": traceID, 
				"delivery_tag":  d.DeliveryTag,
			})
			failedMap[d.DeliveryTag] = fmt.Errorf("%w: invalid JSON: %v", rabbitmq_common.ErrFatal, err)
			continue
		}

		batchItems = append(batchItems, incomingport.BatchItem{
			MessageID: d.DeliveryTag,
			TraceID:   traceID,
			Source:    dto.Source,
			AdID:      dto.SourceID,
			Category:  dto.Category,
			ParsedAt:  dto.ParsedAt,
			Payload:   dto.RawData,
			Status:    dto.Status,
			TaskID:    dto.TaskID,
		})
	}

	if len(batchItems) == 0 {
		return failedMap // all messages bad
	}

	result := a.svc.ProcessBatch(ctx, batchItems)

	// db or publisher failed
	if result.BatchError != nil {
		batchLogger.Error(ctx, "Batch processing failed globally", result.BatchError, nil)

		var processedErr error
		switch {
		case errors.Is(result.BatchError, context.Canceled):
			processedErr = fmt.Errorf("%w: %v", rabbitmq_common.ErrRequeue, result.BatchError)

		case errors.Is(result.BatchError, outgoingport.ErrDatabaseAccess) ||
			errors.Is(result.BatchError, outgoingport.ErrQueuePublishFailure):

			time.Sleep(potentialShortTermErrorSleep)
			processedErr = result.BatchError // Обычная ошибка вызывает Nack -> Requeue

		default:
			// Неизвестная дичь - кидаем в DLX
			processedErr = fmt.Errorf("%w: %v", rabbitmq_common.ErrFatal, result.BatchError)
		}

		
		for _, item := range batchItems {
			if _, alreadyFailed := result.ItemErrors[item.MessageID]; !alreadyFailed {
				failedMap[item.MessageID] = processedErr
			}
		}
		return failedMap
	}

	// 4. Обработка ИНДИВИДУАЛЬНЫХ ошибок домена (Валидация, бизнес-логика)
	for msgID, err := range result.ItemErrors {
		// Ошибки домена ретраить бессмысленно - сразу в DLX
		if errors.Is(err, errorsx.ErrDomainValidation) || errors.Is(err, errorsx.ErrDomainLogic) || errors.Is(err, outgoingport.ErrCorruptDataInDB) {
			failedMap[msgID] = fmt.Errorf("%w: %v", rabbitmq_common.ErrFatal, err)
		} else {
			// На всякий случай обычный ретрай
			failedMap[msgID] = err
		}
	}

	batchLogger.Debug(ctx, "Batch processed. Acking valid messages.", outgoingport.Fields{
		"failed_count": len(failedMap),
	})

	return failedMap
}

// Start реализует EventListenerPort
func (a *RabbitMQListingConsumerAdapter) Start(ctx context.Context) error {
	return a.consumer.StartConsuming(ctx)
}

// Close реализует EventListenerPort
func (a *RabbitMQListingConsumerAdapter) Close() error {
	return a.consumer.Close()
}
