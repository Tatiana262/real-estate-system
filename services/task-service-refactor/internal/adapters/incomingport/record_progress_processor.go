package incomingport

import (
	"context"

	"github.com/google/uuid"
)

type ProgressBatchItem struct {
	TaskID  uuid.UUID
	TraceID string
	New     int
	Updated int
	Pinged  int
	Errors  int
}

type RecordProgressProcessor interface {
	ProcessProgressBatch(ctx context.Context, items []ProgressBatchItem) map[uuid.UUID]error
}
