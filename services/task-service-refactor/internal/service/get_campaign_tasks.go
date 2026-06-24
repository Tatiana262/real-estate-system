package service

import (
	"context"
	"fmt"

	"task-service-refactor/internal/contextkeys"
	"task-service-refactor/internal/domain/aggregate"
	"task-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

func (s *TaskService) GetCampaignTasks(ctx context.Context, campaignID uuid.UUID) ([]*aggregate.Task, error) {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component": "TaskService",
		"method":    "GetCampaignTasks",
		"campaign_id":   campaignID.String(),
	})

	tasks, err := s.repo.GetByCampaignID(ctx, campaignID)
	if err != nil {
		logger.Error(ctx, "Fail to get campaign tasks", err, nil)
		return nil, fmt.Errorf("fail to get campaign tasks: %w", err)
	}

	return tasks, nil
}
