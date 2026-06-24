package valueobject

import (
	"time"

	"github.com/google/uuid"
)

type NormalizationTask struct {
	TraceID  string 
	GlobalTaskId uuid.UUID
	AdID     AdID
	Strategy ProcessingStrategy
	ParsedAt time.Time
	Category string
	Status   string
	Payload map[string]any 
}

func NewNormalizationTask(traceID string, globalTaskId uuid.UUID, adID AdID, strategy ProcessingStrategy, parsedAt time.Time, 
		payload map[string]any, status string, category string) NormalizationTask {
	return NormalizationTask{
		TraceID:  traceID,
		GlobalTaskId: globalTaskId,
		AdID:     adID,
		Strategy: strategy,
		ParsedAt: parsedAt,
		Status: status,
		Payload: payload,
		Category: category,
	}
}