package publisher

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"kufar-parser-service-refactor/internal/contextkeys"
	"kufar-parser-service-refactor/internal/domain/entity"
	"kufar-parser-service-refactor/internal/domain/valueobject"
	"kufar-parser-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

const publishTimeout = 10*time.Second

func (p *RabbitMQPublisherAdapter) PublishLink(ctx context.Context, link valueobject.LinkInfo, taskID uuid.UUID) error {
	adapterLogger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component":   "RabbitMQPublisher",
		"routing_key": p.linksRoutingKey,
		"ad_id":       link.AdID,
	})

	linkDTO := LinkInfoDTO{
		AdID:   link.AdID,
		TaskID: taskID,
	}

	linkJSON, err := json.Marshal(linkDTO)
	if err != nil {
		adapterLogger.Error(ctx, "Failed to marshal link dto to JSON", err, nil)
		return fmt.Errorf("failed to marshal link dto to JSON: %w", err)
	}

	msg := amqp.Publishing{
		ContentType:  "application/json", 
		Body:         linkJSON,
		DeliveryMode: amqp.Persistent, 
		Timestamp:    time.Now(),
		Priority:     ParseNewLinkPriority,
		Headers:      make(amqp.Table),
	}

	traceID := contextkeys.TraceIDFromContext(ctx)
	if traceID != "" {
		msg.Headers["x-trace-id"] = traceID
	}

	publishCtx, cancel := context.WithTimeout(ctx, publishTimeout) // Таймаут 10 секунд на публикацию
	defer cancel()

	err = p.producer.Publish(publishCtx, p.linksRoutingKey, msg)
	if err != nil {
		adapterLogger.Error(ctx, "Failed to publish link", err, nil)
		return fmt.Errorf("failed to publish link with AdID %d: %w", link.AdID, err)
	}

	adapterLogger.Debug(ctx, "Successfully published link", nil)
	return nil
}

func (p *RabbitMQPublisherAdapter) PublishListing(ctx context.Context, listing *entity.RawListing, taskID uuid.UUID) error {
	adapterLogger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component":   "RabbitMQPublisher",
		"routing_key": p.listingsRoutingKey,
		"ad_id":       listing.SourceID,
	})

	listingDTO := mapEntityToListingDTO(listing, taskID)

	recordJSON, err := json.Marshal(listingDTO)
	if err != nil {
		adapterLogger.Error(ctx, "Failed to marshal listing DTO to JSON", err, nil)
		return fmt.Errorf("failed to marshal listing DTO to JSON for ad %s: %w", listing.SourceID(), err)
	}

	msg := amqp.Publishing{
		ContentType:  "application/json",
		Body:         recordJSON,
		DeliveryMode: amqp.Persistent,
		Timestamp:    time.Now(),
		Headers:      make(amqp.Table),
	}

	traceID := contextkeys.TraceIDFromContext(ctx)
	if traceID != "" {
		msg.Headers["x-trace-id"] = traceID
	}

	publishCtx, cancel := context.WithTimeout(ctx, publishTimeout)
	defer cancel()

	err = p.producer.Publish(publishCtx, p.listingsRoutingKey, msg)
	if err != nil {
		adapterLogger.Error(ctx, "Failed to publish listing", err, nil)
		return err
	}

	adapterLogger.Debug(ctx, "Successfully published listing", nil)
	return nil
}
