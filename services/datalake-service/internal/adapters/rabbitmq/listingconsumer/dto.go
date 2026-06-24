package listingconsumer

import (
	"time"

	"github.com/google/uuid"
)

type ListingDTO struct {
	SourceID  string                 `json:"source_id"`
	Source    string                 `json:"source"`
	Category  string                 `json:"category"`
	ParsedAt  time.Time              `json:"parsed_at"`
	RawData   map[string]interface{} `json:"raw_data"`
	RawLabels map[string]string      `json:"raw_labels"`
	Status    string                 `json:"status"`

	TaskID uuid.UUID `json:"task_id"`
}
