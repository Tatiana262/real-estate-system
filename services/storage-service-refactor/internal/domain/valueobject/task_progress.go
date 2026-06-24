package valueobject

import "github.com/google/uuid"

type TaskProgress struct {
	TaskID       uuid.UUID
	TraceID      string
	SavedNew     int
	SavedUpdates int
	Pings        int
	Failed       int
}

func NewTaskProgress(taskId uuid.UUID, savedNew, savedUpdate, pings, failures int) TaskProgress {
	return TaskProgress{
		TaskID:       taskId,
		SavedNew:     savedNew,
		SavedUpdates: savedUpdate,
		Pings:        pings,
		Failed:       failures,
	}
}
