package incomingport

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// BatchItem абстрагирует сообщение из очереди
type BatchItem struct {
	MessageID uint64 // DeliveryTag
	TraceID   string
	Source    string
	AdID      string
	Category  string
	ParsedAt  time.Time
	Payload   map[string]any
	Status    string                

	TaskID    uuid.UUID
}

// BatchResult возвращается из Use Case
type BatchResult struct {
	// ItemErrors содержит ошибки конкретных сообщений (MessageID -> error)
	ItemErrors map[uint64]error
	// BatchError содержит глобальную ошибку (например, недоступна БД)
	BatchError error
}

type ListingProcessor interface {
	ProcessBatch(ctx context.Context, items []BatchItem) BatchResult
}
