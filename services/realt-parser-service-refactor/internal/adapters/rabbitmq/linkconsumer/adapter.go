package linkconsumer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"real-estate-system/pkg/rabbitmq/rabbitmq_common"
	"real-estate-system/pkg/rabbitmq/rabbitmq_consumer"
	"time"

	"realt-parser-service-refactor/internal/adapters/incomingport"
	"realt-parser-service-refactor/internal/adapters/rabbitmq"
	"realt-parser-service-refactor/internal/contextkeys"
	"realt-parser-service-refactor/internal/domain/errorsx"
	"realt-parser-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	potentialShortTermErrorSleep = 30 * time.Second
	potentialBanSleep            = 5 * time.Minute
)

type RabbitMQLinkConsumerAdapter struct {
	consumer rabbitmq_consumer.Consumer
	svc      incomingport.LinkProcessor
	logger   outgoingport.LoggerPort
}

func NewRabbitMQLinkConsumerAdapter(
	consumerCfg rabbitmq_consumer.ConsumerConfig,
	svc incomingport.LinkProcessor,
	logger outgoingport.LoggerPort,
	connManager *rabbitmq_common.ConnectionManager,
) (*RabbitMQLinkConsumerAdapter, error) {
	adapter := &RabbitMQLinkConsumerAdapter{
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

func (a *RabbitMQLinkConsumerAdapter) messageHandler(ctx context.Context, d amqp.Delivery) (err error) {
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

	msgLogger.Debug(ctx, "Received new link", nil)

	var linkDTO LinkInfoDTO
	if err := json.Unmarshal(d.Body, &linkDTO); err != nil {
		msgLogger.Error(ctx, "Error unmarshalling DTO", err, nil) // ретрай не нужен
		return fmt.Errorf("%w: invalid JSON format: %v", rabbitmq_common.ErrFatal, err)
	}

	// Обогащаем логгер данными из задачи
	linkLogger := msgLogger.WithFields(outgoingport.Fields{
		"ad_url":   linkDTO.AdURL,
		"task_id": linkDTO.TaskID.String(),
	})
	// linkLogger.Info(ctx, "!!!!! NEW LINK !!!!!!", nil)

	ctx = contextkeys.ContextWithLogger(ctx, linkLogger)

	// Адаптер вызывает UseCase
	err = a.svc.Fetch(ctx, linkDTO.AdURL, linkDTO.AdID, linkDTO.TaskID)
	if err != nil {
		linkLogger.Error(ctx, "Service failed", err, nil) 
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
				return fmt.Errorf("%w: %v", rabbitmq_common.ErrFatal, err)
			
			case errors.Is(err, outgoingport.ErrDatabaseAccess) ||
				errors.Is(err, outgoingport.ErrFetchInfrastructureFailure) ||
				errors.Is(err, outgoingport.ErrQueuePublishFailure):
				linkLogger.Warn(ctx, "Infrastructure outage, pausing...", outgoingport.Fields{"error": err.Error()})

				// Для базы или сети 30 сек - 1 мин достаточно
				time.Sleep(potentialShortTermErrorSleep)
				return err

			case errors.Is(err, outgoingport.ErrRateLimit):
				time.Sleep(potentialBanSleep)
				return err
				
		}

		// Если это ErrFetchInfrastructureFailure или ErrQueuePublishFailure,
		// код дойдет сюда. Мы просто возвращаем ошибку брокеру.
		// Пакет rabbitmq поймет, что это НЕ ErrFatal, и отправит сообщение на РЕТРАЙ.
		return err
	}

	linkLogger.Debug(ctx, "Link processed successfully", nil)
	return nil
}

// Start реализует EventListenerPort
func (a *RabbitMQLinkConsumerAdapter) Start(ctx context.Context) error {
	return a.consumer.StartConsuming(ctx)
}

// Close реализует EventListenerPort
func (a *RabbitMQLinkConsumerAdapter) Close() error {
	return a.consumer.Close()
}
