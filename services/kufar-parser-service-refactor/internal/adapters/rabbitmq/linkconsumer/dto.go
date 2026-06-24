package linkconsumer

import "github.com/google/uuid"

type LinkInfoDTO struct {
	AdID   int64     `json:"ad_id"`
	TaskID uuid.UUID `json:"task_id"`
}