package entity

import (
	"fmt"
	"time"

	"kufar-parser-service-refactor/internal/domain/errorsx"
	"kufar-parser-service-refactor/internal/domain/valueobject"
)

type RawListing struct {
	sourceID  string
	source    string
	category  valueobject.Category
	parsedAt  time.Time
	rawData   map[string]interface{}
	rawLabels map[string]string
	status    valueobject.Status
}

func (r *RawListing) SourceID() string { return r.sourceID }
func (r *RawListing) Source() string { return r.source }
func (r *RawListing) Category() valueobject.Category { return r.category }
func (r *RawListing) ParsedAt() time.Time { return r.parsedAt }
func (r *RawListing) Status() valueobject.Status { return r.status }
func (r *RawListing) RawData() map[string]interface{} { return r.rawData }
func (r *RawListing) RawLabels() map[string]string { return r.rawLabels }

const kufarSource string = "kufar"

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
		sourceID:  id,
		source:    kufarSource,
		category:  cat,
		parsedAt:  parsedAt,
		rawData:   rawData,
		rawLabels: rawLabels,
		status:    st,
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
		sourceID: id,
		source:    kufarSource,
		parsedAt: parsedAt,
		status:   st,
	}, nil
}
