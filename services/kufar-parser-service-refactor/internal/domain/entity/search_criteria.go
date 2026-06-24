package entity

import (
	"fmt"
	"time"

	"kufar-parser-service-refactor/internal/domain/errorsx"
	"kufar-parser-service-refactor/internal/domain/valueobject"

	"github.com/google/uuid"
)

type SearchCriteria struct {
	id       uuid.UUID
	category valueobject.Category
	location valueobject.Location
	sourcesProgresses  []valueobject.SearchSourceProgress
}

func (s *SearchCriteria) ID() uuid.UUID { return s.id }
func (s *SearchCriteria) Category() valueobject.Category { return s.category }
func (s *SearchCriteria) Location() valueobject.Location { return s.location }
func (s *SearchCriteria) SourcesProgresses() []valueobject.SearchSourceProgress { return s.sourcesProgresses }

func NewSearchCriteria(
	id uuid.UUID, category string, location string,
) (*SearchCriteria, error) {
	return buildSearchCriteria(uuid.New(), category, location, nil)
}

func RestoreSearchCriteria(id uuid.UUID, category string, location string, searchSourceProgresses map[string]time.Time) (*SearchCriteria, error) {
	return buildSearchCriteria(id, category, location, searchSourceProgresses)
}

func buildSearchCriteria(id uuid.UUID, category string, location string, searchSourceProgresses map[string]time.Time) (*SearchCriteria, error) {
	cat, err := valueobject.NewCategory(category)
	if err != nil {
		return nil, fmt.Errorf("entity validation error: %w", err)
	}
	loc, err := valueobject.NewLocation(location)
	if err != nil {
		return nil, fmt.Errorf("entity validation error: %w", err)
	}

	sources := make([]valueobject.SearchSourceProgress, 0, len(searchSourceProgresses))
	for sourceType, time := range searchSourceProgresses {
		st, err := valueobject.NewSourceType(sourceType)
		if err != nil {
			return nil, fmt.Errorf("entity validation error: %w", err)
		}

		sp, err := valueobject.NewSearchSourceProgress(st, time)
		if err != nil {
			return nil, fmt.Errorf("entity validation error: %w", err)
		}

		sources = append(sources, sp)
	}

	if id == uuid.Nil {
		return nil, errorsx.ErrEntityIdRequired
	}

	return &SearchCriteria{
		id:       id,
		category: cat,
		location: loc,
		sourcesProgresses:  sources,
	}, nil
}
