package rabbitmq_consumer

import (
	"context"
	"errors"
	"fmt"

	"real-estate-system/pkg/rabbitmq/rabbitmq_common"

	amqp "github.com/rabbitmq/amqp091-go"
)

// MessageHandler функция-обработчик для полученных сообщений
type MessageHandler func(ctx context.Context, delivery amqp.Delivery) error

// Consumer структура для управления потребителем
type DistributingConsumer struct {
	baseConsumer *baseConsumer
	handler      MessageHandler
}

// NewConsumer создает нового потребителя
func NewDistributingConsumer(cfg ConsumerConfig, handler MessageHandler, connManager *rabbitmq_common.ConnectionManager) (*DistributingConsumer, error) {
	bc, err := newBaseConsumer(cfg, connManager)
	if err != nil {
		return nil, fmt.Errorf("distributing Consumer: %w", err)
	}

	if handler == nil {
		return nil, fmt.Errorf("distributing Consumer: message handler is required")
	}

	c := &DistributingConsumer{
		baseConsumer: bc,
		handler:      handler,
	}

	return c, nil
}

// StartConsuming начинает потребление сообщений
func (c *DistributingConsumer) StartConsuming(ctx context.Context) error {
	if c.baseConsumer.channel == nil || c.baseConsumer.connection == nil || c.baseConsumer.connection.IsClosed() {
		return fmt.Errorf("distributing Consumer: not connected. Please create a new consumer or ensure connection is stable")
	}

	msgs, err := c.baseConsumer.channel.Consume(
		c.baseConsumer.actualQueueName, // Используем актуальное имя очереди
		c.baseConsumer.config.ConsumerTag,
		false, // auto-ack
		c.baseConsumer.config.ExclusiveConsumer,
		false, // no-local
		false, // no-wait
		nil,   // args
	)
	if err != nil {
		return fmt.Errorf("distributing Consumer %s: failed to register a consumer on queue '%s': %w", c.baseConsumer.config.ConsumerTag, c.baseConsumer.actualQueueName, err)
	}

	// Канал может закрыться из-за ошибки в сообщении, а соединение останется жить.
	notifyClose := make(chan *amqp.Error, 1) // Буферизируем, чтобы не блокировать RabbitMQ
	c.baseConsumer.channel.NotifyClose(notifyClose)

	c.baseConsumer.Logger.Info(ctx, "[*] Waiting for messages on queue", map[string]any{
		"queue_name": c.baseConsumer.actualQueueName,
	})

	for {
		select {
		case <-ctx.Done():
			c.baseConsumer.Logger.Debug(ctx, "Context cancelled. Shutting down consumer.", map[string]any{
				"consumer_tag": c.baseConsumer.config.ConsumerTag,
			})
			return nil // Штатный выход

		case err := <-notifyClose:
			c.baseConsumer.Logger.Error(ctx, err, "Channel closed for consumer.", map[string]any{
				"consumer_tag": c.baseConsumer.config.ConsumerTag,
			})
			return fmt.Errorf("channel closed: %w", err) // Возвращаем ошибку, чтобы вызывающий код мог пересоздать консьюмер

		case d, ok := <-msgs:
			if !ok {
				c.baseConsumer.Logger.Debug(ctx, "Deliveries channel closed by RabbitMQ for consumer. Exiting loop.", map[string]any{
					"consumer_tag": c.baseConsumer.config.ConsumerTag,
				})
				return fmt.Errorf("deliveries channel closed")
			}

			// Запускаем обработчик для каждого сообщения в новой горутине
			c.baseConsumer.wg.Add(1) // Увеличиваем счетчик WaitGroup
			go func(delivery amqp.Delivery) {
				defer c.baseConsumer.wg.Done() // Уменьшаем счетчик, когда горутина завершается

				c.baseConsumer.Logger.Debug(ctx, "[->] Started processing message", map[string]any{
					"consumer_tag": c.baseConsumer.config.ConsumerTag,
					"delivery_tag": delivery.DeliveryTag,
				})

				processErr := c.handler(ctx, delivery) // Используем обработчик

				if processErr == nil {
					// подтверждаем
					_ = delivery.Ack(false)
					c.baseConsumer.Logger.Debug(ctx, "[+] Message Ack'd", map[string]any{
						"consumer_tag": c.baseConsumer.config.ConsumerTag,
						"delivery_tag": delivery.DeliveryTag,
					})
					return
				}

				c.baseConsumer.Logger.Error(ctx, processErr, "Handler error for message", map[string]any{
					"consumer_tag": c.baseConsumer.config.ConsumerTag,
					"delivery_tag": delivery.DeliveryTag,
				})

				switch {
				case errors.Is(processErr, rabbitmq_common.ErrFatal):
					c.baseConsumer.Logger.Error(ctx, processErr, "Fatal error, routing to final DLX directly")
					// СРАЗУ публикуем в финальный DLX, минуя цикл ретраев!
					c.baseConsumer.publishToFinalDLX(ctx, delivery)
					return

				case errors.Is(processErr, rabbitmq_common.ErrRequeue):
					c.baseConsumer.Logger.Info(ctx, "Requeueing message due to graceful shutdown", nil)
					_ = delivery.Nack(false, true) 
					return
				}

				if !c.baseConsumer.config.EnableRetryMechanism {
					c.baseConsumer.Logger.Info(ctx, "Retry disabled. Nacking message to DLX.", map[string]any{
						"consumer_tag": c.baseConsumer.config.ConsumerTag,
					})
					_ = delivery.Nack(false, false) 
					return
				}

				// Считаем, сколько раз сообщение уже умирало
				deathCount := c.baseConsumer.getDeathCount(delivery, c.baseConsumer.actualQueueName)

				if deathCount < int64(c.baseConsumer.config.MaxRetries) {
					// Лимит не достигнут, отправляем в цикл ретрая через Nack(requeue=false)
					c.baseConsumer.Logger.Info(ctx, "Retrying message", map[string]any{
						"consumer_tag": c.baseConsumer.config.ConsumerTag,
						"delivery_tag": delivery.DeliveryTag,
						"death_count":  deathCount,
					})
					_ = delivery.Nack(false, false)
				} else {
					// Лимит ретраев исчерпан, публикуем в финальный DLX
					c.baseConsumer.Logger.Info(ctx, "Max retries reached for message. Publishing to final DLX.", map[string]any{
						"consumer_tag": c.baseConsumer.config.ConsumerTag,
						"delivery_tag": delivery.DeliveryTag,
					})

					c.baseConsumer.publishToFinalDLX(ctx, delivery)
				}
			}(d)
		}
	}
	
}

// Close закрывает канал потребителя
func (c *DistributingConsumer) Close() error {
	c.baseConsumer.Logger.Debug(context.Background(), "Closing consumer")

	return c.baseConsumer.Close()
}

// func (c *DistributingConsumer) publishToFinalDLX(ctx context.Context, delivery amqp.Delivery) {
// 	var err error
// 	for i := 0; i < 3; i++ {
// 		err = c.baseConsumer.finalDlxPublisher.Publish(
// 			context.Background(),
// 			c.baseConsumer.config.FinalDLQRoutingKey,
// 			amqp.Publishing{
// 				ContentType:  delivery.ContentType,
// 				Body:         delivery.Body,
// 				Headers:      delivery.Headers,
// 				Timestamp:    time.Now(),
// 				DeliveryMode: amqp.Persistent,
// 			},
// 		)
// 		if err == nil {
// 			break
// 		}
// 		time.Sleep(500 * time.Millisecond)
// 	}

// 	if err != nil {
// 		c.baseConsumer.Logger.Error(ctx, err, "Failed to publish to final DLX after all retries. Dropping message", map[string]any{
// 			"consumer_tag": c.baseConsumer.config.ConsumerTag,
// 			"delivery_tag": delivery.DeliveryTag,
// 		})
// 		_ = delivery.Ack(false)
// 	} else {
// 		// Успешно опубликовали, подтверждаем оригинал
// 		c.baseConsumer.Logger.Info(ctx, "Successfully published to final DLX", map[string]any{
// 			"consumer_tag": c.baseConsumer.config.ConsumerTag,
// 			"delivery_tag": delivery.DeliveryTag,
// 		})
// 		_ = delivery.Ack(false)
// 	}
// }
