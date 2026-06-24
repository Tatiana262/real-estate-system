package outgoingport

import (
	"context"
	"realt-parser-service-refactor/internal/domain/entity"
	"realt-parser-service-refactor/internal/domain/valueobject"
	"time"

	"github.com/google/uuid"
)

type Repositorier interface {
	// GetSearchCriteriaById(ctx context.Context, id uuid.UUID) (*entity.SearchCriteria, error)
	GetCriteriaWithProgress(ctx context.Context, categoryCode string, locationCode string) (*entity.SearchCriteria, error)
	UpdateSourceProgress(ctx context.Context, criteriaID uuid.UUID, sourceType valueobject.SourceType, lastRunTime time.Time) error
}