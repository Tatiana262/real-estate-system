package expectedcountconsumer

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

type RabbitMQExpectedItemsConsumerAdapter struct {
	consumer rabbitmq_consumer.Consumer
	svc      incomingport.StartWithExpectationProcessor
	logger   outgoingport.LoggerPort
}

func NewRabbitMQExpectedItemsConsumerAdapter(
	consumerCfg rabbitmq_consumer.ConsumerConfig,
	batchSize int,
	batchTimeout time.Duration,
	svc incomingport.StartWithExpectationProcessor,
	logger outgoingport.LoggerPort,
	connManager *rabbitmq_common.ConnectionManager,
) (*RabbitMQExpectedItemsConsumerAdapter, error) {
	adapter := &RabbitMQExpectedItemsConsumerAdapter{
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

func (a *RabbitMQExpectedItemsConsumerAdapter) batchMessageHandler(ctx context.Context, deliveries []amqp.Delivery) map[uint64]error {
	logger := contextkeys.LoggerFromContext(ctx)
	failedMap := make(map[uint64]error)

	latestExpectations := make(map[uuid.UUID]incomingport.ExpectationsBatchItem)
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

		var msg ExpectedCountDTO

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

		latestExpectations[taskID] = incomingport.ExpectationsBatchItem{
			TaskID:        taskID,
			ExpectedItems: msg.Total,
			TraceID:       traceID,
		}

		tagsByTask[taskID] = append(tagsByTask[taskID], d.DeliveryTag)
	}

	if len(latestExpectations) == 0 {
		return failedMap // Все сообщения были кривыми
	}

	// 2. Отправляем агрегированные данные в Сервис
	var batchItems []incomingport.ExpectationsBatchItem
	for _, item := range latestExpectations {
		batchItems = append(batchItems, item)
	}

	// Сервис возвращает мапу ошибок: TaskID -> error
	serviceErrors := a.svc.StartTasksWithExpectation(ctx, batchItems)

	// 3. Мапим доменные ошибки обратно в DeliveryTags
	for taskID, svcErr := range serviceErrors {
		var finalErr error

		switch {
		case errors.Is(svcErr, context.Canceled):
			finalErr = fmt.Errorf("%w: %v", rabbitmq_common.ErrRequeue, svcErr)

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

func (a *RabbitMQExpectedItemsConsumerAdapter) Start(ctx context.Context) error {
	return a.consumer.StartConsuming(ctx)
}

func (a *RabbitMQExpectedItemsConsumerAdapter) Close() error {
	return a.consumer.Close()
}
