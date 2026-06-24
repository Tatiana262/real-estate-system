package publisher

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"datalake-service/internal/contextkeys"
	"datalake-service/internal/domain/valueobject"
	"datalake-service/internal/service/outgoingport"

	amqp "github.com/rabbitmq/amqp091-go"
)

const publishTimeout = 10 * time.Second

func (p *RabbitMQPublisherAdapter) Publish(ctx context.Context, task valueobject.NormalizationTask) error {
	var routingKey string
	switch task.Strategy {
	case valueobject.StrategyFullRecompute:
		routingKey = p.recomputeRoutingKey
	case valueobject.StrategyAttributesOnly:
		routingKey = p.attributesOnlyRoutingKey
	case valueobject.StrategySkip:
		routingKey = p.skipRoutingKey
	}

	adapterLogger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component":   "RabbitMQPublisher",
		"routing_key": routingKey,
		"ad_id":       task.AdID.SourceAdID,
		"source":      task.AdID.Source,
	})

	var taskDTO any
	if task.Strategy == valueobject.StrategySkip {
		taskDTO = mapToPingTaskDTO(task)
	} else {
		taskDTO = mapToNormalizationTaskDTO(task)
	}

	taskJSON, err := json.Marshal(taskDTO)
	if err != nil {
		adapterLogger.Error(ctx, "Failed to marshal task dto to JSON", err, nil)
	}

	msg := amqp.Publishing{
		ContentType:  "application/json",
		Body:         taskJSON,
		DeliveryMode: amqp.Persistent,
		Timestamp:    time.Now(),
		Headers:      make(amqp.Table),
	}

	if task.TraceID != "" {
		msg.Headers["x-trace-id"] = task.TraceID
	}

	publishCtx, cancel := context.WithTimeout(ctx, publishTimeout) // Таймаут 10 секунд на публикацию
	defer cancel()

	err = p.producer.Publish(publishCtx, routingKey, msg)
	if err != nil {
		adapterLogger.Error(ctx, "Failed to publish normalization task", err, nil)
		return fmt.Errorf("failed to publish task for AdID %s: %w", task.AdID.SourceAdID, err)
	}

	adapterLogger.Debug(ctx, "Successfully published normalization task", nil)
	return nil
}
