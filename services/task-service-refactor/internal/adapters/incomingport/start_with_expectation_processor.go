package incomingport

import (
	"context"

	"github.com/google/uuid"
)

type ExpectationsBatchItem struct {
	TaskID        uuid.UUID
	TraceID       string
	ExpectedItems int
}

type StartWithExpectationProcessor interface {
	StartTasksWithExpectation(ctx context.Context, items []ExpectationsBatchItem) map[uuid.UUID]error
}
