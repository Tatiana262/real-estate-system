package linkpublisher

import (
	"actualization-service-refactor/internal/adapters/rabbitmq"
	"actualization-service-refactor/internal/contextkeys"
	"actualization-service-refactor/internal/domain/valueobject"
	"actualization-service-refactor/internal/service/outgoingport"
	"context"
	"encoding/json"
	"fmt"
	"real-estate-system/pkg/rabbitmq/rabbitmq_producer"
	"strconv"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

type LinkPublisherAdapter struct {
	producer *rabbitmq_producer.Publisher

	routingKeyKufar string
	routingKeyRealt string

}

func NewLinkPublisher(p *rabbitmq_producer.Publisher, routingKeyKufar, routingKeyRealt string) *LinkPublisherAdapter {
	return &LinkPublisherAdapter{
		producer:   p,
		routingKeyKufar: routingKeyKufar,
		routingKeyRealt: routingKeyRealt,
	}
}

const publishTimeout = 10*time.Second

func (p *LinkPublisherAdapter) PublishLinkTask(ctx context.Context, taskID uuid.UUID, obj valueobject.StorageObject, strategy valueobject.Strategy) error {
	adapterLogger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component":   "LinkPublisherAdapter",
		"ad_id":       obj.ID,
		"ad_source":   obj.Source,
	})

	id, err := strconv.ParseInt(obj.ID, 10, 64)
	if err != nil {
		// adapterLogger.Error(ctx, "Failed to parse id to int", err, nil)
		return fmt.Errorf("%w: failed to parse id %s to int: %v", outgoingport.ErrDataUnprocessable, obj.ID, err)
	}

	var linkTask any
	var routingKey string
	switch obj.Source{
	case valueobject.KufarSource:
		linkTask = KufarLinkInfoDTO{
			AdID: id,
			TaskID: taskID,
		}
		routingKey = p.routingKeyKufar

	case valueobject.RealtSource:
		linkTask = RealtLinkInfoDTO{
			AdID: id,
			AdURL: obj.Link,
			TaskID: taskID,
		}
		routingKey = p.routingKeyRealt
	}

	linkJSON, err := json.Marshal(linkTask)
	if err != nil {
		// adapterLogger.Error(ctx, "Failed to marshal link task to JSON", err, nil)
		return fmt.Errorf("%w: failed to marshal link task to JSON: %v", outgoingport.ErrDataUnprocessable, err)
	}


	var priority uint8
	switch strategy {
	case valueobject.StrategyActualizeActive:
		priority = rabbitmq.ACTUALIZE_ACTIVE
	case valueobject.StrategyActualizeArch:
		priority = rabbitmq.ACTUALIZE_ARCHIVED
	case valueobject.StrategyActualizeOne:
		priority = rabbitmq.ACTUALIZE_OBJECT
	}
	

	msg := amqp.Publishing{
		ContentType:  "application/json", 
		Body:         linkJSON,
		DeliveryMode: amqp.Persistent, 
		Timestamp:    time.Now(),
		Priority:     priority,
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
		// adapterLogger.Error(ctx, "Failed to publish link task", err, nil)
		return fmt.Errorf("%w: %v", outgoingport.ErrQueueInfrastructure, err)
	}

	adapterLogger.Debug(ctx, "Successfully published link", nil)
	return nil
}