package valueobject

import (
	"storage-service-refactor/internal/domain/errorsx"
	"time"
)

type PingTask struct {
	SourceID AdID
	ParsedAt time.Time
	UpdatedAt time.Time
}

func NewPingTask(id, source string, parsedAt time.Time, updatedAt time.Time) (PingTask, error) {
	sourceAdId, err := NewAdID(source, id)
	if err != nil {
		return PingTask{}, err
	}

	if parsedAt.IsZero() {
		return PingTask{}, errorsx.ErrInvalidParsedAt
	}

	if updatedAt.IsZero() {
		return PingTask{}, errorsx.ErrInvalidListedAt
	}

	return PingTask{
		SourceID: sourceAdId,
		ParsedAt: parsedAt,
		UpdatedAt: updatedAt,
	}, nil
}
