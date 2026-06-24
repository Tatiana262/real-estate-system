package upsertconsumer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"real-estate-system/pkg/rabbitmq/rabbitmq_common"
	"real-estate-system/pkg/rabbitmq/rabbitmq_consumer"
	"time"

	"storage-service-refactor/internal/adapters/incomingport"
	"storage-service-refactor/internal/adapters/rabbitmq"
	"storage-service-refactor/internal/contextkeys"
	"storage-service-refactor/internal/domain/errorsx"
	"storage-service-refactor/internal/domain/valueobject"
	"storage-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

const potentialShortTermErrorSleep = 30 * time.Second

type RabbitMQUpsertConsumerAdapter struct {
	consumer rabbitmq_consumer.Consumer
	svc      incomingport.UpsertProcessor
	logger   outgoingport.LoggerPort
}

func NewRabbitMQUpsertConsumerAdapter(
	consumerCfg rabbitmq_consumer.ConsumerConfig,
	batchSize int,
	batchTimeout time.Duration,
	svc incomingport.UpsertProcessor,
	logger outgoingport.LoggerPort,
	connManager *rabbitmq_common.ConnectionManager,
) (*RabbitMQUpsertConsumerAdapter, error) {
	adapter := &RabbitMQUpsertConsumerAdapter{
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

func (a *RabbitMQUpsertConsumerAdapter) batchMessageHandler(ctx context.Context, deliveries []amqp.Delivery) map[uint64]error {
	failedMap := make(map[uint64]error)

	batchTraceID := uuid.New().String()

	batchLogger := a.logger.WithFields(outgoingport.Fields{
		"batch_trace_id": batchTraceID,
		"batch_size":     len(deliveries),
	})
	ctx = contextkeys.ContextWithLogger(ctx, batchLogger)

	batchLogger.Debug(ctx, "Processing new batch", nil)

	var batchItems []incomingport.UpsertBatchItem

	for _, d := range deliveries {
		traceID, ok := d.Headers["x-trace-id"].(string)
		if !ok || traceID == "" {
			traceID = uuid.New().String() // Фолбэк, если парсер забыл прислать
		}

		var rootDto UpsertDTO
		if err := json.Unmarshal(d.Body, &rootDto); err != nil {
			batchLogger.Error(ctx, "invalid JSON", err, outgoingport.Fields{
				"trace_id":     traceID,
				"delivery_tag": d.DeliveryTag,
			})
			failedMap[d.DeliveryTag] = fmt.Errorf("%w: invalid JSON: %v", rabbitmq_common.ErrFatal, err)
			continue
		}

		item := incomingport.UpsertBatchItem{
			TaskID: rootDto.TaskID,
			MessageID: d.DeliveryTag,
			SemanticVector: rootDto.SemanticVector,
			TraceID:   rootDto.TraceID,
			General:   rootDto.General,
		}

		switch rootDto.General.Category {
		case valueobject.Apartment:
			var apt incomingport.ApartmentDTO
			if err := json.Unmarshal(rootDto.CategoryRaw, &apt); err != nil {
				failedMap[d.DeliveryTag] = fmt.Errorf("%w: invalid JSON: %v", rabbitmq_common.ErrFatal, err)
				continue
			}
			item.SpecificData = apt

		case valueobject.House:
			var hs incomingport.HouseDTO
			if err := json.Unmarshal(rootDto.CategoryRaw, &hs); err != nil {
				failedMap[d.DeliveryTag] = fmt.Errorf("%w: invalid JSON: %v", rabbitmq_common.ErrFatal, err)
				continue
			}
			item.SpecificData = hs

		case valueobject.Commercial: // Убедитесь, что эта константа есть в valueobject
			var comm incomingport.CommercialDTO
			if err := json.Unmarshal(rootDto.CategoryRaw, &comm); err != nil {
				failedMap[d.DeliveryTag] = fmt.Errorf("%w: invalid JSON: %v", rabbitmq_common.ErrFatal, err)
				continue
			}
			item.SpecificData = comm

		case valueobject.GarageAndParking: 
			var gp incomingport.GarageAndParkingDTO
			if err := json.Unmarshal(rootDto.CategoryRaw, &gp); err != nil {
				failedMap[d.DeliveryTag] = fmt.Errorf("%w: invalid JSON: %v", rabbitmq_common.ErrFatal, err)
				continue
			}
			item.SpecificData = gp

		case valueobject.Plot:
			var plot incomingport.PlotDTO
			if err := json.Unmarshal(rootDto.CategoryRaw, &plot); err != nil {
				failedMap[d.DeliveryTag] = fmt.Errorf("%w: invalid JSON: %v", rabbitmq_common.ErrFatal, err)
				continue
			}
			item.SpecificData = plot

		case valueobject.Room:
			var room incomingport.RoomDTO
			if err := json.Unmarshal(rootDto.CategoryRaw, &room); err != nil {
				failedMap[d.DeliveryTag] = fmt.Errorf("%w: invalid JSON: %v", rabbitmq_common.ErrFatal, err)
				continue
			}
			item.SpecificData = room

		case valueobject.NewBuilding:
			var newBld incomingport.NewBuildingDTO
			if err := json.Unmarshal(rootDto.CategoryRaw, &newBld); err != nil {
				failedMap[d.DeliveryTag] = fmt.Errorf("%w: invalid JSON: %v", rabbitmq_common.ErrFatal, err)
				continue
			}
			item.SpecificData = newBld

		case valueobject.Hotel:
			var htl incomingport.HotelDTO
			if err := json.Unmarshal(rootDto.CategoryRaw, &htl); err != nil {
				failedMap[d.DeliveryTag] = fmt.Errorf("%w: invalid JSON: %v", rabbitmq_common.ErrFatal, err)
				continue
			}
			item.SpecificData = htl

		default:
			failedMap[d.DeliveryTag] = fmt.Errorf("%w: unknown category: %s", rabbitmq_common.ErrFatal, rootDto.General.Category)
			continue
		}

		batchItems = append(batchItems, item)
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

	for msgID, err := range result.ItemErrors {
		// Ошибки домена ретраить бессмысленно - сразу в DLX
		if errors.Is(err, errorsx.ErrDomainValidation) || errors.Is(err, errorsx.ErrDomainLogic) {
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
func (a *RabbitMQUpsertConsumerAdapter) Start(ctx context.Context) error {
	return a.consumer.StartConsuming(ctx)
}

// Close реализует EventListenerPort
func (a *RabbitMQUpsertConsumerAdapter) Close() error {
	return a.consumer.Close()
}
