package valueobject

import (
	"fmt"
	"realt-parser-service-refactor/internal/domain/errorsx"
	"time"
)

type SearchSourceProgress struct {
	Type        SourceType
	LastRunTime time.Time
}

func NewSearchSourceProgress(sourceType SourceType, lastRunTime time.Time) (SearchSourceProgress, error) {
	if lastRunTime.IsZero() {
		return SearchSourceProgress{}, fmt.Errorf("entity validation error: %w", errorsx.ErrSearchSourceProgressTimeValidation)
	}
	return SearchSourceProgress{
		Type:        sourceType,
		LastRunTime: lastRunTime,
	}, nil
}
