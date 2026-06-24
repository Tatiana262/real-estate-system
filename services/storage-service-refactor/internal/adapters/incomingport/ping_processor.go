package incomingport

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type PingBatchItem struct {
	TaskID     uuid.UUID
	TraceID    string
	MessageID  uint64
	Source     string
	SourceAdID string
	ParsedAt   time.Time
	UpdatedAt   time.Time
}

type PingProcessor interface {
	ProcessBatch(ctx context.Context, items []PingBatchItem) BatchResult
}
