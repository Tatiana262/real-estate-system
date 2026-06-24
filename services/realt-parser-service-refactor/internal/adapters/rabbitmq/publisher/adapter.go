package publisher

import "real-estate-system/pkg/rabbitmq/rabbitmq_producer"

type RabbitMQPublisherAdapter struct {
	producer *rabbitmq_producer.Publisher

	linksRoutingKey    string
	listingsRoutingKey string
}

func NewRabbitMQPublisher(p *rabbitmq_producer.Publisher, linksKey, listingsKey string) *RabbitMQPublisherAdapter {
	return &RabbitMQPublisherAdapter{
		producer:           p,
		linksRoutingKey:    linksKey,
		listingsRoutingKey: listingsKey,
	}
}
