package incomingport

import "context"

type ScheduledRunsProcessor interface {
	ProcessScheduledRuns(ctx context.Context) error
}