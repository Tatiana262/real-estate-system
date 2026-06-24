package publisher

import (
	"time"

	"realt-parser-service-refactor/internal/domain/entity"

	"github.com/google/uuid"
)

type LinkInfoDTO struct {
	AdID   int64     `json:"ad_id"`
	AdURL  string    `json:"ad_url"`
	TaskID uuid.UUID `json:"task_id"`
}

type ListingDTO struct {
	SourceID  string                 `json:"source_id"`
	Source    string                 `json:"source"`
	Category  string                 `json:"category"`
	ParsedAt  time.Time              `json:"parsed_at"`
	RawData   map[string]interface{} `json:"raw_data,omitempty"`
	RawLabels map[string]string      `json:"raw_labels,omitempty"`
	Status    string                 `json:"status"`

	TaskID uuid.UUID `json:"task_id"`
}

func mapEntityToListingDTO(e *entity.RawListing, taskID uuid.UUID) ListingDTO {
	return ListingDTO{
		SourceID:  e.SourceID,
		Source:    string(e.Source), // Если Source это valueobject
		Category:  string(e.Category),
		ParsedAt:  e.ParsedAt,
		RawData:   e.RawData,
		RawLabels: e.RawLabels,
		Status:    string(e.Status), // Предполагается, что в сущности есть такой флаг

		TaskID: taskID,
	}
}
