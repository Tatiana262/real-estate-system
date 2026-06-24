package taskclient

import "github.com/google/uuid"



type CreateTaskRequest struct {
	CampaignID     string `json:"campaign_id,omitempty"`     
	TargetEntityID string `json:"target_entity_id,omitempty"`
	Origin         string  `json:"origin"`
}

type CreateTaskResponse struct {
	TaskID uuid.UUID `json:"task_id"`
}