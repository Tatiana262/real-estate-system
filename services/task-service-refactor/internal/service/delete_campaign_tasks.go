package service

import (
	"context"
	"fmt"

	"task-service-refactor/internal/contextkeys"
	"task-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

func (s *TaskService) DeleteCampaignTasks(ctx context.Context, campId uuid.UUID) error {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component":   "TaskService",
		"method":      "DeleteCampaignTasks",
		"campaign_id": campId.String(),
	})

	count, err := s.repo.DeleteByCampaignId(ctx, campId)
	if err != nil {
		logger.Error(ctx, "Failed to delete tasks by campaign id", err, nil)
		return fmt.Errorf("failed to delete tasks by campaign id: %w", err)
	}

	logger.Info(ctx, "Campaign tasks deleted", outgoingport.Fields{
		"tasks_deleted": count,
	})

	return nil
}
