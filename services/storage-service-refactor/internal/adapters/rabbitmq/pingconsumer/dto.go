package pingconsumer

import (
	"time"

	"github.com/google/uuid"
)

type Metadata struct {
	UpdatedAt *time.Time `json:"updated_at"`
}

// PingDTO - легковесное сообщение для обновления метаданных.
type PingDTO struct {
	TaskID     uuid.UUID `json:"task_id"`
	// Strategy   string    `json:"strategy"`
	Source     string    `json:"source"`
	SourceAdID string    `json:"source_ad_id"`
	ParsedAt   time.Time `json:"parsed_at"`
	// Category   string    `json:"category"`
	// Status     string    `json:"status"`
	Metadata   Metadata  `json:"metadata"`
}
