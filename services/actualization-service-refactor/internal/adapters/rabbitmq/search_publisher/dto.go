package searchpublisher

import "github.com/google/uuid"

type TaskDTO struct {
	Category string    `json:"category"`
	Location string    `json:"location"`
	TaskID   uuid.UUID `json:"task_id"`
}