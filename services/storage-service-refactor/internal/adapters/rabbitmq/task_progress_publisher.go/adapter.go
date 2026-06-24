package taskprogresspublisher

import (
	"context"
	"encoding/json"
	"fmt"
	"real-estate-system/pkg/rabbitmq/rabbitmq_producer"
	"storage-service-refactor/internal/contextkeys"
	"storage-service-refactor/internal/domain/valueobject"
	"storage-service-refactor/internal/service/outgoingport"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQProgressPublisherAdapter struct {
	producer *rabbitmq_producer.Publisher

	routingKey string
}

func NewRabbitMQProgressPublisherAdapter(p *rabbitmq_producer.Publisher, routingKey string) *RabbitMQProgressPublisherAdapter {
	return &RabbitMQProgressPublisherAdapter{
		producer:           p,
		routingKey:    routingKey,
	}
}


const publishTimeout = 10*time.Second

func (p *RabbitMQProgressPublisherAdapter) PublishProgress(ctx context.Context, progress valueobject.TaskProgress) error {
	adapterLogger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component":   "RabbitMQProgressPublisherAdapter",
		"routing_key": p.routingKey,
		"task_id":       progress.TaskID.String(),
	})

	progressDTO := ProgressDTO{
		TaskID: progress.TaskID.String(),
		New: progress.SavedNew,
		Updated: progress.SavedUpdates,
		Pinged: progress.Pings,
		Errors: progress.Failed,
	}

	progressJSON, err := json.Marshal(progressDTO)
	if err != nil {
		adapterLogger.Error(ctx, "Failed to marshal progress dto to JSON", err, nil)
		return fmt.Errorf("failed to marshal progress dto to JSON: %w", err)
	}

	msg := amqp.Publishing{
		ContentType:  "application/json", 
		Body:         progressJSON,
		DeliveryMode: amqp.Persistent, 
		Timestamp:    time.Now(),
		Headers:      make(amqp.Table),
	}

	if progress.TraceID != "" {
		msg.Headers["x-trace-id"] = progress.TraceID
	}

	publishCtx, cancel := context.WithTimeout(ctx, publishTimeout) // Таймаут 10 секунд на публикацию
	defer cancel()

	err = p.producer.Publish(publishCtx, p.routingKey, msg)
	if err != nil {
		adapterLogger.Error(ctx, "Failed to publish progress", err, nil)
		return fmt.Errorf("failed to publish progress for task %s: %w", progress.TaskID.String(), err)
	}

	adapterLogger.Debug(ctx, "Successfully published progress", nil)
	return nil
}

