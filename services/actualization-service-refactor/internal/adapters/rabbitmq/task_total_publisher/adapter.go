package tasktotalpublisher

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

type TaskTotalPublisherAdapter struct {
	producer *rabbitmq_producer.Publisher

	routingKey string
}


const publishTimeout = 10 * time.Second

func NewTaskTotalPublisherAdapter(p *rabbitmq_producer.Publisher, routingKey string) *TaskTotalPublisherAdapter {
	return &TaskTotalPublisherAdapter{
		producer:   p,
		routingKey: routingKey,
	}
}

func (r *TaskTotalPublisherAdapter) PublishTotal(ctx context.Context, taskID uuid.UUID, total int) error {
	adapterLogger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component":   "TaskTotalPublisherAdapter",
		"routing_key": r.routingKey,
		"task_id":     taskID.String(),
	})

	traceID := contextkeys.TraceIDFromContext(ctx)

	expDTO := ExpectedCountDTO{
		TaskID: taskID.String(),
		Total:  total,
	}

	expJSON, err := json.Marshal(expDTO)
	if err != nil {
		// adapterLogger.Error(ctx, "Failed to marshal expectations dto to JSON", err, nil)
		return fmt.Errorf("%w: failed to marshal expectations dto to JSON: %v", outgoingport.ErrDataUnprocessable, err)
	}

	msg := amqp.Publishing{
		ContentType:  "application/json",
		Body:         expJSON,
		DeliveryMode: amqp.Persistent,
		Timestamp:    time.Now(),
		Headers:      make(amqp.Table),
	}

	if traceID != "" {
		msg.Headers["x-trace-id"] = traceID
	}

	publishCtx, cancel := context.WithTimeout(ctx, publishTimeout) // Таймаут 10 секунд на публикацию
	defer cancel()

	err = r.producer.Publish(publishCtx, r.routingKey, msg)
	if err != nil {
		// adapterLogger.Error(ctx, "Failed to publish expectations", err, nil)
		return fmt.Errorf("%w: %v", outgoingport.ErrQueueInfrastructure, err)
	}

	adapterLogger.Debug(ctx, "Successfully published expectations", nil)

	return nil
}