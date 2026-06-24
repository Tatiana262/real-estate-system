package incomingport

import (
	"context"

	"github.com/google/uuid"
)

type DeleteCampaignTasksProcessor interface {
	DeleteCampaignTasks(ctx context.Context, campId uuid.UUID) error
}