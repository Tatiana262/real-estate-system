package taskconsumer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"real-estate-system/pkg/rabbitmq/rabbitmq_common"
	"real-estate-system/pkg/rabbitmq/rabbitmq_consumer"
	"time"

	"kufar-parser-service-refactor/internal/adapters/incomingport"
	"kufar-parser-service-refactor/internal/adapters/rabbitmq"
	"kufar-parser-service-refactor/internal/contextkeys"
	"kufar-parser-service-refactor/internal/domain/errorsx"
	"kufar-parser-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	potentialShortTermErrorSleep = 30 * time.Second
	potentialBanSleep            = 5 * time.Minute
)

type RabbitMQTaskConsumerAdapter struct {
	consumer rabbitmq_consumer.Consumer
	svc      incomingport.TaskProcessor
	logger   outgoingport.LoggerPort
}

func NewRabbitMQTaskConsumerAdapter(
	consumerCfg rabbitmq_consumer.ConsumerConfig,
	svc incomingport.TaskProcessor,
	logger outgoingport.LoggerPort,
	connManager *rabbitmq_common.ConnectionManager,
) (*RabbitMQTaskConsumerAdapter, error) {
	adapter := &RabbitMQTaskConsumerAdapter{
		svc:    svc,
		logger: logger,
	}

	pkgLogger := logger.WithFields(outgoingport.Fields{"component": "DistributingConsumer", "consumer_tag": consumerCfg.ConsumerTag})
	consumerCfg.Logger = rabbitmq.NewPkgLoggerBridge(pkgLogger)

	consumer, err := rabbitmq_consumer.NewDistributingConsumer(consumerCfg, adapter.messageHandler, connManager)
	if err != nil {
		return nil, fmt.Errorf("failed to create RabbitMQ consumer for tasks: %w", err)
	}
	adapter.consumer = consumer

	return adapter, nil
}

// messageHandler - приватный метод адаптера
func (a *RabbitMQTaskConsumerAdapter) messageHandler(ctx context.Context, d amqp.Delivery) (err error) {
	traceID, ok := d.Headers["x-trace-id"].(string)
	if !ok || traceID == "" {
		traceID = uuid.New().String()
	}

	// Создаем логгер для этого конкретного сообщения
	msgLogger := a.logger.WithFields(outgoingport.Fields{
		"trace_id":     traceID,
		"delivery_tag": d.DeliveryTag,
		"consumer_tag": d.ConsumerTag,
	})

	// Создаем контекст и кладем в него логгер
	ctx = contextkeys.ContextWithTraceID(ctx, traceID)

	msgLogger.Info(ctx, "Received new task for find objects", nil)

	var taskDTO TaskDTO
	if err := json.Unmarshal(d.Body, &taskDTO); err != nil {
		msgLogger.Error(ctx, "Error unmarshalling task DTO", err, nil) // ретрай не нужен
		return fmt.Errorf("%w: invalid JSON format: %v", rabbitmq_common.ErrFatal, err)
	}

	taskLogger := msgLogger.WithFields(outgoingport.Fields{
		"task_id": taskDTO.TaskID.String(),
	})
	ctx = contextkeys.ContextWithLogger(ctx, taskLogger)


	err = a.svc.Fetch(ctx, taskDTO.Category, taskDTO.Location, taskDTO.TaskID)
	if err != nil {
		taskLogger.Error(ctx, "Service failed", err, nil) 
		switch {
			case errors.Is(err, context.Canceled):
				return fmt.Errorf("%w: %v", rabbitmq_common.ErrRequeue, err) 
			// ОШИБКИ ДАННЫХ (Scan, JSON, 400 Bad Request, Validation)
			// Ретрай бесполезен. Сразу в DLX без задержек.
			case errors.Is(err, outgoingport.ErrDataUnprocessable) ||
				errors.Is(err, outgoingport.ErrUnexpectedStatus) ||
				errors.Is(err, errorsx.ErrDomainValidation) ||
				errors.Is(err, errorsx.ErrDomainLogic):
				// Возвращаем пакету rabbitmq сигнал "СРАЗУ В DLX!"
				return fmt.Errorf("%w: fatal orchestration error: %v", rabbitmq_common.ErrFatal, err)
			
			case errors.Is(err, outgoingport.ErrDatabaseAccess) ||
				errors.Is(err, outgoingport.ErrFetchInfrastructureFailure) ||
				errors.Is(err, outgoingport.ErrQueuePublishFailure):
				taskLogger.Warn(ctx, "Infrastructure outage, pausing...", outgoingport.Fields{"error": err.Error()})

				// Для базы или сети 30 сек - 1 мин достаточно
				time.Sleep(potentialShortTermErrorSleep)
				return err

			case errors.Is(err, outgoingport.ErrRateLimit):
				time.Sleep(potentialBanSleep)
				return err
		}

		return err
	}

	taskLogger.Info(ctx, "Task processed successfully", nil)
	return nil
}


// Start реализует EventListenerPort
func (a *RabbitMQTaskConsumerAdapter) Start(ctx context.Context) error {
	return a.consumer.StartConsuming(ctx)
}

// Close реализует EventListenerPort
func (a *RabbitMQTaskConsumerAdapter) Close() error {
	return a.consumer.Close()
}
