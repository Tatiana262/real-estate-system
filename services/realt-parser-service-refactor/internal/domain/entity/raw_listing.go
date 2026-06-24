package entity

import (
	"fmt"
	"time"

	"realt-parser-service-refactor/internal/domain/errorsx"
	"realt-parser-service-refactor/internal/domain/valueobject"
)

type RawListing struct {
	SourceID  string
	Source    string
	Category  valueobject.Category
	ParsedAt  time.Time
	RawData   map[string]interface{}
	RawLabels map[string]string
	Status    valueobject.Status
}

const realtSource string = "realt"

func NewRawListing(
	id string, category string, parsedAt time.Time,
	rawData map[string]interface{}, rawLabels map[string]string,
) (*RawListing, error) {
	cat, err := valueobject.NewCategory(category)
	if err != nil {
		return nil, fmt.Errorf("entity validation error: %w", err)
	}

	st, err := valueobject.NewStatus("active")
	if err != nil {
		return nil, fmt.Errorf("entity validation error: %w", err)
	}

	switch {
	case id == "":
		return nil, fmt.Errorf("entity validation error: %w", errorsx.ErrEntityIdRequired)
	case parsedAt.IsZero():
		return nil, fmt.Errorf("entity validation error: %w", errorsx.ErrRawListingParsedAtValidation)
	case rawData == nil:
		return nil, fmt.Errorf("entity validation error: %w", errorsx.ErrRawListingRawDataValidation)

	}

	return &RawListing{
		SourceID:  id,
		Source:    realtSource,
		Category:  cat,
		ParsedAt:  parsedAt,
		RawData:   rawData,
		RawLabels: rawLabels,
		Status:    st,
	}, nil
}

func NewRawArchivedListing(id string, parsedAt time.Time) (*RawListing, error) {
	st, err := valueobject.NewStatus("archived")
	if err != nil {
		return nil, fmt.Errorf("entity validation error: %w", err)
	}

	switch {
	case id == "":
		return nil, fmt.Errorf("entity validation error: %w", errorsx.ErrEntityIdRequired)
	case parsedAt.IsZero():
		return nil, fmt.Errorf("entity validation error: %w", errorsx.ErrRawListingParsedAtValidation)
	}

	return &RawListing{
		SourceID:  id,
		Source:    realtSource,
		ParsedAt:  parsedAt,
		Status:    st,
	}, nil
}