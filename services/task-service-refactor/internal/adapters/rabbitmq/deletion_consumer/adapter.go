package deletionconsumer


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

type RabbitMQDeletionConsumerAdapter struct {
	consumer rabbitmq_consumer.Consumer
	svc      incomingport.DeleteCampaignTasksProcessor //
	logger   outgoingport.LoggerPort
}

func NewRabbitMQDeletionConsumerAdapter(
	consumerCfg rabbitmq_consumer.ConsumerConfig,
	svc incomingport.DeleteCampaignTasksProcessor,
	logger outgoingport.LoggerPort,
	connManager *rabbitmq_common.ConnectionManager,
) (*RabbitMQDeletionConsumerAdapter, error) {
	adapter := &RabbitMQDeletionConsumerAdapter{
		svc:    svc,
		logger: logger,
	}

	pkgLogger := logger.WithFields(outgoingport.Fields{"component": "DistributingConsumer", "consumer_tag": consumerCfg.ConsumerTag})
	consumerCfg.Logger = rabbitmq.NewPkgLoggerBridge(pkgLogger)

	consumer, err := rabbitmq_consumer.NewDistributingConsumer(consumerCfg, adapter.messageHandler, connManager)
	if err != nil {
		return nil, fmt.Errorf("failed to create RabbitMQ consumer for links: %w", err)
	}
	adapter.consumer = consumer
	return adapter, nil
}

func (a *RabbitMQDeletionConsumerAdapter) messageHandler(ctx context.Context, d amqp.Delivery) (err error) {
	traceID, ok := d.Headers["x-trace-id"].(string)
	if !ok || traceID == "" {
		traceID = uuid.New().String()
	}

	msgLogger := a.logger.WithFields(outgoingport.Fields{
		"trace_id":     traceID,
		"delivery_tag": d.DeliveryTag,
		"consumer_tag": d.ConsumerTag,
	})

	// логер и trace_id в контекст
	ctx = contextkeys.ContextWithTraceID(ctx, traceID)

	msgLogger.Debug(ctx, "Received new deletion task", nil)

	var campDTO CampaignIdDTO
	if err := json.Unmarshal(d.Body, &campDTO); err != nil {
		msgLogger.Error(ctx, "Error unmarshalling DTO", err, nil) // ретрай не нужен
		return fmt.Errorf("%w: invalid JSON format: %v", rabbitmq_common.ErrFatal, err)
	}

	campID, err := uuid.Parse(campDTO.CampaignId)
	if err != nil {
		return fmt.Errorf("%w: invalid campaign UUID", rabbitmq_common.ErrFatal)
	}

	err = a.svc.DeleteCampaignTasks(ctx, campID)
	if err != nil {
		switch {
		case errors.Is(err, context.Canceled):
			return fmt.Errorf("%w: %v", rabbitmq_common.ErrRequeue, err)

		case errors.Is(err, errorsx.ErrDomainValidation) ||
			errors.Is(err, errorsx.ErrDomainLogic) ||
			errors.Is(err, outgoingport.ErrDataUnprocessable):
			return fmt.Errorf("%w: %v", rabbitmq_common.ErrFatal, err)

		case errors.Is(err, outgoingport.ErrDatabaseAccess):
			msgLogger.Warn(ctx, "Infrastructure outage, pausing...", outgoingport.Fields{"error": err.Error()})
			time.Sleep(potentialShortTermErrorSleep)
			return err
		}

		return err
	}


	msgLogger.Debug(ctx, "Deletion task processed successfully", nil)
	return nil
}

func (a *RabbitMQDeletionConsumerAdapter) Start(ctx context.Context) error {
	return a.consumer.StartConsuming(ctx)
}

func (a *RabbitMQDeletionConsumerAdapter) Close() error {
	return a.consumer.Close()
}
