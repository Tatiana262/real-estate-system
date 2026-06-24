package linkpublisher

import "github.com/google/uuid"

type KufarLinkInfoDTO struct {
	AdID   int64     `json:"ad_id"`
	TaskID uuid.UUID `json:"task_id"`
}

type RealtLinkInfoDTO struct {
	AdID   int64     `json:"ad_id"`
	AdURL  string	 `json:"ad_url"`
	TaskID uuid.UUID `json:"task_id"`
}