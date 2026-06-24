package searchpublisher

import (
	"actualization-service-refactor/internal/adapters/rabbitmq"
	"actualization-service-refactor/internal/contextkeys"
	"actualization-service-refactor/internal/domain/valueobject"
	"actualization-service-refactor/internal/service/outgoingport"
	"context"
	"encoding/json"
	"fmt"
	"real-estate-system/pkg/rabbitmq/rabbitmq_producer"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

type SearchPublisherAdapter struct {
	producer *rabbitmq_producer.Publisher

	routingKeyKufar string
	routingKeyRealt string
}

func NewSearchPublisher(p *rabbitmq_producer.Publisher, routingKeyKufar, routingKeyRealt string) *SearchPublisherAdapter {
	return &SearchPublisherAdapter{
		producer:        p,
		routingKeyKufar: routingKeyKufar,
		routingKeyRealt: routingKeyRealt,
	}
}

const publishTimeout = 10 * time.Second

func (p *SearchPublisherAdapter) PublishParseCommand(ctx context.Context, taskID uuid.UUID, target valueobject.Target) error {
	adapterLogger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component":   "LinkPublisherAdapter",
		"category":       target.Category(),
		"location": target.Location(),
		"source": target.Source(),
	})

	taskDTO := TaskDTO{
		Category: target.Category(),
		Location: target.Location(),
		TaskID: taskID,
	}

	var routingKey string
	switch target.Source() {
	case valueobject.KufarSource:
		routingKey = p.routingKeyKufar

	case valueobject.RealtSource:
		routingKey = p.routingKeyRealt
	}

	linkJSON, err := json.Marshal(taskDTO)
	if err != nil {
		adapterLogger.Error(ctx, "Failed to marshal search task to JSON", err, nil)
		return fmt.Errorf("%w: failed to marshal search task to JSON: %v", outgoingport.ErrDataUnprocessable, err)
	}

	msg := amqp.Publishing{
		ContentType:  "application/json", 
		Body:         linkJSON,
		DeliveryMode: amqp.Persistent, 
		Timestamp:    time.Now(),
		Priority:     rabbitmq.FIND_NEW_OBJECTS,
		Headers:      make(amqp.Table),
	}

	traceID := contextkeys.TraceIDFromContext(ctx)
	if traceID != "" {
		msg.Headers["x-trace-id"] = traceID
	}

	publishCtx, cancel := context.WithTimeout(ctx, publishTimeout) // Таймаут 10 секунд на публикацию
	defer cancel()

	err = p.producer.Publish(publishCtx, routingKey, msg)
	if err != nil {
		adapterLogger.Error(ctx, "Failed to publish search task", err, nil)
		return fmt.Errorf("%w: %v", outgoingport.ErrQueueInfrastructure, err)
	}

	adapterLogger.Debug(ctx, "Successfully published search", nil)
	return nil

}