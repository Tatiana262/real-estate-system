package reporter

import (
	"context"
	"encoding/json"
	"fmt"
	"real-estate-system/pkg/rabbitmq/rabbitmq_producer"
	"time"

	"kufar-parser-service-refactor/internal/contextkeys"
	"kufar-parser-service-refactor/internal/domain/valueobject"
	"kufar-parser-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

type TaskExpectationsReporter struct {
	producer *rabbitmq_producer.Publisher

	routingKey string
}

func NewTaskExpectationsReporter(p *rabbitmq_producer.Publisher, routingKey string) *TaskExpectationsReporter {
	return &TaskExpectationsReporter{
		producer:   p,
		routingKey: routingKey,
	}
}

const publishTimeout = 10 * time.Second

func (r *TaskExpectationsReporter) Report(ctx context.Context, taskID uuid.UUID, report valueobject.TaskReport) error {
	adapterLogger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component":   "TaskExpectationsReporter",
		"routing_key": r.routingKey,
		"task_id":     taskID.String(),
	})

	traceID := contextkeys.TraceIDFromContext(ctx)

	expDTO := ExpectedCountDTO{
		TaskID: taskID.String(),
		Total:  report.NewLinksFound,
	}

	expJSON, err := json.Marshal(expDTO)
	if err != nil {
		adapterLogger.Error(ctx, "Failed to marshal expectations dto to JSON", err, nil)
		return fmt.Errorf("failed to marshal expectations dto to JSON: %w", err)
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
		adapterLogger.Error(ctx, "Failed to publish expectations", err, nil)
		return fmt.Errorf("failed to publish expectations for task %s: %w", taskID.String(), err)
	}

	adapterLogger.Debug(ctx, "Successfully published expectations", nil)
	return nil
}
