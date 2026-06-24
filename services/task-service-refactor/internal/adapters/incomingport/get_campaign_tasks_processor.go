package incomingport

import (
	"context"

	"task-service-refactor/internal/domain/aggregate"

	"github.com/google/uuid"
)

type GetCampaignTasksProcessor interface {
	GetCampaignTasks(ctx context.Context, campaignID uuid.UUID) ([]*aggregate.Task, error)
}
