package rabbitmq_consumer

import (
	"context"
	"errors"
	"fmt"
	"real-estate-system/pkg/rabbitmq/rabbitmq_common"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// BatchMessageHandler - обработчик для пачки сообщений
// Он принимает срез доставок и должен вернуть ошибку, если пачку нужно вернуть в очередь
type BatchMessageHandler func(ctx context.Context, deliveries []amqp.Delivery) map[uint64]error

// BatchConsumer - структура для управления пакетным потребителем
type BatchConsumer struct {
	baseConsumer *baseConsumer
	handler      BatchMessageHandler
	batchSize    int
	batchTimeout time.Duration
}

// NewBatchConsumer создает нового пакетного потребителя
func NewBatchConsumer(cfg ConsumerConfig, handler BatchMessageHandler, batchSize int, batchTimeout time.Duration, connManager *rabbitmq_common.ConnectionManager) (*BatchConsumer, error) {

	if cfg.PrefetchCount < batchSize {
		// log.Printf("Batch Consumer: Warning: PrefetchCount (%d) is less than BatchSize (%d). Setting PrefetchCount to BatchSize.", cfg.PrefetchCount, batchSize)
		cfg.PrefetchCount = batchSize
	}

	bc, err := newBaseConsumer(cfg, connManager)
	if err != nil {
		return nil, fmt.Errorf("batch Consumer: %w", err)
	}

	if handler == nil {
		return nil, fmt.Errorf("batch Consumer: message handler is required")
	}

	c := &BatchConsumer{
		baseConsumer: bc,
		handler:      handler,
		batchSize:    batchSize,
		batchTimeout: batchTimeout,
	}

	return c, nil

}

// StartConsuming начинает потребление и накопление сообщений
func (c *BatchConsumer) StartConsuming(ctx context.Context) error {
	if c.baseConsumer.channel == nil || c.baseConsumer.connection.IsClosed() {
		return fmt.Errorf("batch Consumer: not connected")
	}

	msgs, err := c.baseConsumer.channel.Consume(
		c.baseConsumer.actualQueueName,
		c.baseConsumer.config.ConsumerTag,
		false, // auto-ack = false
		c.baseConsumer.config.ExclusiveConsumer,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("batch Consumer: failed to register a consumer: %w", err)
	}

	notifyClose := make(chan *amqp.Error, 1)
	c.baseConsumer.channel.NotifyClose(notifyClose)

	c.baseConsumer.Logger.Info(ctx, "[*] Waiting for messages on queue", map[string]any{
		"queue_name": c.baseConsumer.actualQueueName,
		"batch_size": c.batchSize,
		"batch_timeout": c.batchTimeout,
	})

	batch := make([]amqp.Delivery, 0, c.batchSize)
	timer := time.NewTimer(c.batchTimeout)
	if !timer.Stop() { <-timer.C }

	for {
		select {
		case <-ctx.Done():
			c.baseConsumer.Logger.Debug(ctx, "Context cancelled. Processing final batch...")
			c.processBatch(ctx, batch)
			return nil
		
		case err := <-notifyClose:
			c.baseConsumer.Logger.Error(ctx, err, "Channel closed. Processing final batch...")
			c.processBatch(ctx, batch)
			return fmt.Errorf("channel closed: %w", err)

		case msg, ok := <-msgs:
			if !ok {
				c.baseConsumer.Logger.Debug(ctx, "Deliveries channel closed. Processing final batch...")
				c.processBatch(ctx, batch)
				return fmt.Errorf("deliveries channel closed")
			}

			// Если это первое сообщение в новой пачке, запускаем таймер
			if len(batch) == 0 {
				timer.Reset(c.batchTimeout)
			}

			batch = append(batch, msg)

			// Если пачка заполнилась, обрабатываем ее немедленно
			if len(batch) >= c.batchSize {

				c.baseConsumer.Logger.Debug(ctx, "Batch size reached. Processing...", map[string]any{
					"batch_size": len(batch),
				})

				// Останавливаем таймер, так как он нам больше не нужен для этой пачки
				if !timer.Stop() {
					<-timer.C
				}
				c.processBatch(ctx, batch)
				batch = make([]amqp.Delivery, 0, c.batchSize) // Создаем новую пустую пачку
			}

		case <-timer.C:
			// Таймер сработал. Обрабатываем то, что успело накопиться
			if len(batch) > 0 {
				c.baseConsumer.Logger.Debug(ctx, "Timeout reached. Processing batch of messages", map[string]any{
					"batch_size": len(batch),
				})
					
				c.processBatch(ctx, batch)
				batch = make([]amqp.Delivery, 0, c.batchSize) // Создаем новую пустую пачку
			}
		}

	}
}

func (c *BatchConsumer) handleSingleFailedMessage(ctx context.Context, d amqp.Delivery, processErr error) {

	switch {
	case errors.Is(processErr, rabbitmq_common.ErrFatal):
		c.baseConsumer.Logger.Error(ctx, processErr, "Fatal error, routing to final DLX directly")
		c.baseConsumer.publishToFinalDLX(ctx, d)
		return

	case errors.Is(processErr, rabbitmq_common.ErrRequeue):
		c.baseConsumer.Logger.Info(ctx, "Requeueing message due to graceful shutdown", nil)
		_ = d.Nack(false, true) 
		return
	}

	if !c.baseConsumer.config.EnableRetryMechanism {
		c.baseConsumer.Logger.Info(ctx, "Retry disabled. Nacking message to DLX.", map[string]any{
			"consumer_tag": c.baseConsumer.config.ConsumerTag,
		})
		_ = d.Nack(false, false) 
		return
	}

    deathCount := c.baseConsumer.getDeathCount(d, c.baseConsumer.actualQueueName)
	if deathCount < int64(c.baseConsumer.config.MaxRetries) {
		// Лимит не достигнут, возвращаем на ретрай
		c.baseConsumer.Logger.Info(ctx, "Nacking message for retry", map[string]any{
			"delivery_tag": d.DeliveryTag,
			"death_count": deathCount,
		})

		_ = d.Nack(false, false) // multiple, requeue=false -> to DLX/retry-loop
	} else {
		// Лимит достигнут, отправляем в финальный DLQ
		c.baseConsumer.Logger.Info(ctx, "Max retries reached for message. Publishing to final DLX.", map[string]any{
			"delivery_tag": d.DeliveryTag,
		})

		c.baseConsumer.publishToFinalDLX(ctx, d)
	}		
}

// processBatch вызывает внешний обработчик и отправляет Ack/Nack
func (c *BatchConsumer) processBatch(ctx context.Context, batch []amqp.Delivery) {
	if len(batch) == 0 {
		return
	}

	failedMap := c.handler(ctx, batch)

	// 1. Если список "неудачников" пуст - всё хорошо, Ack'аем всю пачку.
	if len(failedMap) == 0 {
		lastTag := batch[len(batch)-1].DeliveryTag
		_ = c.baseConsumer.channel.Ack(lastTag, true) // multiple=true
		c.baseConsumer.Logger.Info(ctx, "Successfully Ack'd entire batch", map[string]any{"size": len(batch)})
		return
	}

	for _, d := range batch {
		if err, isFailed := failedMap[d.DeliveryTag]; isFailed {
			// Это "плохое" сообщение. Запускаем для него логику ретрая/DLX.
			c.handleSingleFailedMessage(ctx, d, err)
		} else {
			// Это "хорошее" сообщение. Подтверждаем его.
			_ = d.Ack(false) // multiple=false
		}
	}
}

// Close дожидается завершения обработки последней пачки и закрывает соединение
func (c *BatchConsumer) Close() error {
	c.baseConsumer.Logger.Debug(context.Background(), "Closing consumer")

	return c.baseConsumer.Close()
}
