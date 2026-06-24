package progressconsumer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"real-estate-system/pkg/rabbitmq/rabbitmq_common"
	"real-estate-system/pkg/rabbitmq/rabbitmq_consumer"
	"time"

	"task-service-refactor/internal/adapters/incomingport"
	"task-service-refactor/internal/adapters/rabbitmq"
	"task-service-refactor/internal/contextkeys"
	"task-service-refactor/internal/domain/errorsx"
	"task-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

const potentialShortTermErrorSleep = 30 * time.Second

type RabbitMQProgressConsumerAdapter struct {
	consumer rabbitmq_consumer.Consumer
	svc      incomingport.RecordProgressProcessor
	logger   outgoingport.LoggerPort
}

func NewRabbitMQProgressConsumerAdapter(
	consumerCfg rabbitmq_consumer.ConsumerConfig,
	batchSize int,
	batchTimeout time.Duration,
	svc incomingport.RecordProgressProcessor,
	logger outgoingport.LoggerPort,
	connManager *rabbitmq_common.ConnectionManager,
) (*RabbitMQProgressConsumerAdapter, error) {
	adapter := &RabbitMQProgressConsumerAdapter{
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

func (a *RabbitMQProgressConsumerAdapter) batchMessageHandler(ctx context.Context, deliveries []amqp.Delivery) map[uint64]error {
	logger := contextkeys.LoggerFromContext(ctx)
	failedMap := make(map[uint64]error)

	// Ключ - TaskID, Значение - Суммарный прогресс
	aggregatedProgress := make(map[uuid.UUID]*incomingport.ProgressBatchItem)
	// Ключ - TaskID, Значение - список тегов сообщений RabbitMQ
	tagsByTask := make(map[uuid.UUID][]uint64)

	batchTraceID := uuid.New().String()
	batchLogger := a.logger.WithFields(outgoingport.Fields{
		"batch_trace_id": batchTraceID,
		"batch_size":     len(deliveries),
	})
	ctx = contextkeys.ContextWithLogger(ctx, batchLogger)
	batchLogger.Debug(ctx, "Processing new batch", nil)

	for _, d := range deliveries {
		traceID, ok := d.Headers["x-trace-id"].(string)
		if !ok || traceID == "" {
			traceID = uuid.New().String() // Фолбэк, если парсер забыл прислать
		}

		var msg ProgressDTO

		if err := json.Unmarshal(d.Body, &msg); err != nil {
			a.logger.Error(ctx, "invalid JSON", err, nil)
			failedMap[d.DeliveryTag] = fmt.Errorf("%w: invalid JSON", rabbitmq_common.ErrFatal)
			continue
		}

		taskID, err := uuid.Parse(msg.TaskID)
		if err != nil {
			failedMap[d.DeliveryTag] = fmt.Errorf("%w: invalid UUID", rabbitmq_common.ErrFatal)
			continue
		}

		// Агрегируем
		if existing, ok := aggregatedProgress[taskID]; ok {
			existing.New += msg.New
			existing.Updated += msg.Updated
			existing.Pinged += msg.Pinged
			existing.Errors += msg.Errors
		} else {
			aggregatedProgress[taskID] = &incomingport.ProgressBatchItem{
				TaskID:  taskID,
				TraceID: traceID,
				New:     msg.New,
				Updated: msg.Updated,
				Pinged:  msg.Pinged,
				Errors:  msg.Errors,
			}
		}

		// Запоминаем тег сообщения
		tagsByTask[taskID] = append(tagsByTask[taskID], d.DeliveryTag)
	}

	if len(aggregatedProgress) == 0 {
		return failedMap // Все сообщения были кривыми
	}

	// 2. Отправляем агрегированные данные в Сервис
	var batchItems []incomingport.ProgressBatchItem
	for _, item := range aggregatedProgress {
		batchItems = append(batchItems, *item)
	}

	// Сервис возвращает мапу ошибок: TaskID -> error
	serviceErrors := a.svc.ProcessProgressBatch(ctx, batchItems)

	// 3. Мапим доменные ошибки обратно в DeliveryTags
	for taskID, svcErr := range serviceErrors {
		var finalErr error

		switch {
		case errors.Is(svcErr, context.Canceled):
			finalErr = fmt.Errorf("%w: %v", rabbitmq_common.ErrRequeue, svcErr)

		case errors.Is(svcErr, errorsx.ErrTaskNotStartedYet):
			a.logger.Warn(ctx, "Progress arrived before task started, sending to retry loop", outgoingport.Fields{
				"task_id": taskID,
			})
			finalErr = svcErr //Ретрай

		case errors.Is(svcErr, errorsx.ErrDomainValidation) ||
			errors.Is(svcErr, errorsx.ErrDomainLogic) ||
			errors.Is(svcErr, outgoingport.ErrDataUnprocessable):
			finalErr = fmt.Errorf("%w: %v", rabbitmq_common.ErrFatal, svcErr)

		case errors.Is(svcErr, outgoingport.ErrDatabaseAccess):
			logger.Warn(ctx, "Infrastructure outage, pausing...", outgoingport.Fields{"error": svcErr.Error()})
			time.Sleep(potentialShortTermErrorSleep)
			finalErr = svcErr

		default:
			finalErr = svcErr

		}

		// Применяем ошибку к сообщениям, которые сформировали этот агрегат
		for _, tag := range tagsByTask[taskID] {
			failedMap[tag] = finalErr
		}
	}

	return failedMap
}


func (a *RabbitMQProgressConsumerAdapter) Start(ctx context.Context) error {
	return a.consumer.StartConsuming(ctx)
}


func (a *RabbitMQProgressConsumerAdapter) Close() error {
	return a.consumer.Close()
}
