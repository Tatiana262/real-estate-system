package deletionpublisher

import (
	"actualization-service-refactor/internal/contextkeys"
	"actualization-service-refactor/internal/service/outgoingport"
	"context"
	"encoding/json"
	"fmt"
	"real-estate-system/pkg/rabbitmq/rabbitmq_producer"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

type DeletionPublisherAdapter struct {
	producer *rabbitmq_producer.Publisher

	routingKey string
}

func NewDeletionPublisher(p *rabbitmq_producer.Publisher, routingKey string) *DeletionPublisherAdapter {
	return &DeletionPublisherAdapter{
		producer:        p,
		routingKey: routingKey,
	}
}

const publishTimeout = 10 * time.Second

func (p *DeletionPublisherAdapter) PublishDeletionCommand(ctx context.Context, campID uuid.UUID) error {
	adapterLogger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component": "DeletionPublisherAdapter",
	})

	campDTO := CampaignIdDTO{
		CampaignId: campID.String(),
	}

	campJSON, err := json.Marshal(campDTO)
	if err != nil {
		// adapterLogger.Error(ctx, "Failed to marshal deletion task to JSON", err, nil)
		return fmt.Errorf("%w: failed to marshal deletion task to JSON: %v", outgoingport.ErrDataUnprocessable, err)
	}

	msg := amqp.Publishing{
		ContentType:  "application/json",
		Body:         campJSON,
		DeliveryMode: amqp.Persistent,
		Timestamp:    time.Now(),
		Headers:      make(amqp.Table),
	}

	traceID := contextkeys.TraceIDFromContext(ctx)
	if traceID != "" {
		msg.Headers["x-trace-id"] = traceID
	}

	publishCtx, cancel := context.WithTimeout(ctx, publishTimeout) // Таймаут 10 секунд на публикацию
	defer cancel()

	err = p.producer.Publish(publishCtx, p.routingKey, msg)
	if err != nil {
		// adapterLogger.Error(ctx, "Failed to publish deletion task", err, nil)
		return fmt.Errorf("%w: %v", outgoingport.ErrQueueInfrastructure, err)
	}

	adapterLogger.Debug(ctx, "Successfully published deletion task", nil)
	return nil

}