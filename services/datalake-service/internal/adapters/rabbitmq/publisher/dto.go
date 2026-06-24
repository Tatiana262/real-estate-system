package publisher

import (
	"time"

	"datalake-service/internal/domain/entity"
	"datalake-service/internal/domain/valueobject"

	"github.com/google/uuid"
)

type NormalizationTaskDTO struct {
	GlobalTaskID       uuid.UUID              `json:"task_id"`
	ProcessingStrategy string                 `json:"strategy"`
	Source             string                 `json:"source"`
	SourceAdID         string                 `json:"source_ad_id"`
	ParsedAt           time.Time              `json:"parsed_at"`
	Category           string                 `json:"category"`
	Status             string                 `json:"status"`
	Metadata           map[string]interface{} `json:"metadata"`
	Payload            map[string]interface{} `json:"payload"`
}

type PingTaskDTO struct {
	GlobalTaskID uuid.UUID              `json:"task_id"`
	Source       string                 `json:"source"`
	SourceAdID   string                 `json:"source_ad_id"`
	ParsedAt     time.Time              `json:"parsed_at"`
	Metadata     map[string]interface{} `json:"metadata"`
}

func mapToNormalizationTaskDTO(t valueobject.NormalizationTask) NormalizationTaskDTO {
	dto := NormalizationTaskDTO{
		GlobalTaskID:       t.GlobalTaskId,
		ProcessingStrategy: string(t.Strategy),
		Source:             string(t.AdID.Source),
		SourceAdID:         t.AdID.SourceAdID,
		ParsedAt:           t.ParsedAt,
		Category:           t.Category,
		Status:             t.Status,
		Metadata: extractMetadata(t.Payload),
		Payload: t.Payload,
	}

	return dto
}

func mapToPingTaskDTO(t valueobject.NormalizationTask) PingTaskDTO {
	dto := PingTaskDTO{
		GlobalTaskID:       t.GlobalTaskId,
		Source:             string(t.AdID.Source),
		SourceAdID:         t.AdID.SourceAdID,
		ParsedAt:           t.ParsedAt,
		Metadata: extractMetadata(t.Payload),
	}

	return dto
}

func extractMetadata(rawData map[string]interface{}) map[string]interface{} {
	meta := make(map[string]interface{})
	for _, field := range entity.NoiseFields {
		if val, exists := rawData[field]; exists {
			meta[field] = val
		}
	}
	return meta
}
