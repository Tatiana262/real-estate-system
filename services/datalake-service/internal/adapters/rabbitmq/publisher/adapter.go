package publisher

import "real-estate-system/pkg/rabbitmq/rabbitmq_producer"

type RabbitMQPublisherAdapter struct {
	producer *rabbitmq_producer.Publisher

	recomputeRoutingKey      string
	attributesOnlyRoutingKey string
	skipRoutingKey           string
}

func NewRabbitMQPublisher(
	p *rabbitmq_producer.Publisher, 
	recomputeRoutingKey      string,
	attributesOnlyRoutingKey string,
	skipRoutingKey           string,
) *RabbitMQPublisherAdapter {
	return &RabbitMQPublisherAdapter{
		producer:   p,
		recomputeRoutingKey: recomputeRoutingKey,
		attributesOnlyRoutingKey: attributesOnlyRoutingKey,
		skipRoutingKey: skipRoutingKey,
	}
}
