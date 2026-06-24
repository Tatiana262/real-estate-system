package incomingport

import (
	"context"
	"time"
)

type StaleTasksProcessor interface {
	// FailStaleTasks(ctx context.Context, thresholdDuration time.Duration) (int, error)
	ResolveStaleTasks(ctx context.Context, thresholdDuration time.Duration) (int, error)
}