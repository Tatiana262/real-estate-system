package upsertconsumer

import (
	"encoding/json"

	"storage-service-refactor/internal/adapters/incomingport"

	"github.com/google/uuid"
)

type UpsertDTO struct {
	SourceAdID     string    `json:"ad_id"`
	TraceID        string    `json:"trace_id"`
	TaskID         uuid.UUID `json:"task_id"`
	SemanticVector []float32 `json:"semantic_vector"`

	General     *incomingport.GeneralDTO `json:"general_dto"`
	CategoryRaw json.RawMessage          `json:"category_dto"`
}
