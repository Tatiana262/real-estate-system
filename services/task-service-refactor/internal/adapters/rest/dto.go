package rest

import (
	"time"

	"task-service-refactor/internal/domain/aggregate"

	"github.com/google/uuid"
)


type CreateTaskRequest struct {
	CampaignID     *string `json:"campaign_id,omitempty"`     // Опционально (для плановых)
	TargetEntityID *string `json:"target_entity_id,omitempty"`// Опционально (для одиночных)
	Origin         string  `json:"origin" validate:"required,oneof=SCHEDULED ON_DEMAND MANUALLY_TRIGGERED"`
}

type CreateTaskResponse struct {
	TaskID uuid.UUID `json:"task_id"`
}


type ProgressDTO struct {
	Expected int `json:"expected"`
	New      int `json:"new"`
	Updated  int `json:"updated"`
	Pinged   int `json:"pinged"`
	Errors   int `json:"errors"`
}

type TaskResponse struct {
	ID             string      `json:"id"`
	CampaignID     *string     `json:"campaign_id,omitempty"`
	TargetEntityID *string     `json:"target_entity_id,omitempty"`
	Origin         string      `json:"origin"`
	Status         string      `json:"status"`
	Progress       ProgressDTO `json:"progress"`
	CreatedAt      time.Time   `json:"created_at"`
	UpdatedAt      time.Time   `json:"updated_at"`
	FinishedAt     *time.Time  `json:"finished_at,omitempty"`
}

// MapTaskToDTO конвертирует агрегат в JSON для REST и SSE
func MapTaskToDTO(t *aggregate.Task) TaskResponse {
	var campID, targetID *string

	if t.CampaignID() != nil {
		cid := t.CampaignID().String()
		campID = &cid
	}
	if t.TargetEntityID() != nil {
		tid := t.TargetEntityID().String()
		targetID = &tid
	}

	progress := t.Progress()

	return TaskResponse{
		ID:             t.ID().String(),
		CampaignID:     campID,
		TargetEntityID: targetID,
		Origin:         t.Origin().String(),
		Status:         t.Status().String(),
		Progress: ProgressDTO{
			Expected: progress.Expected,
			New:      progress.New,
			Updated:  progress.Updated,
			Pinged:   progress.Pinged,
			Errors:   progress.Errors,
		},
		CreatedAt:  t.CreatedAt(),
		UpdatedAt:  t.UpdatedAt(),
		FinishedAt: t.FinishedAt(),
	}
}