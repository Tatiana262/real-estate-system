package outgoingport

import (
	"context"

	"actualization-service-refactor/internal/domain/valueobject"

	"github.com/google/uuid"
)

// QueuePublisher — интерфейс для отправки в RabbitMQ
type LinkPublisher interface {
	// Для ACTUALIZE (отправляет конкретную ссылку на парсинг)
	PublishLinkTask(ctx context.Context, taskID uuid.UUID, obj valueobject.StorageObject, strategy valueobject.Strategy) error
}

type SearchPublisher interface {
	// Для SEARCH_NEW
	PublishParseCommand(ctx context.Context, taskID uuid.UUID, target valueobject.Target) error
}