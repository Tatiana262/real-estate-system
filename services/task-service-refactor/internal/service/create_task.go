package service

import (
	"context"
	"fmt"

	"task-service-refactor/internal/contextkeys"
	"task-service-refactor/internal/domain/aggregate"
	"task-service-refactor/internal/domain/valueobject"
	"task-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

func (s *TaskService) CreateTask(
	ctx context.Context,
	id uuid.UUID,
	campaignID *uuid.UUID,
	targetID *uuid.UUID,
	origin string,
	userId uuid.UUID,
) error {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component": "TaskService",
		"method":    "CreateTask",
		"task_id":   id.String(),
		"origin": origin,
		"user_id": userId.String(),
	})

	orig, err := valueobject.NewOrigin(origin)
	if err != nil {
		return err
	}
	
	task := aggregate.NewTask(id, campaignID, targetID, orig, userId)
	if err := s.repo.Save(ctx, task); err != nil {
		logger.Error(ctx, "Fail to save task", err, nil)
		return fmt.Errorf("fail to save task: %w", err)
	}

	s.notifier.NotifyTaskUpdated(ctx, task)

	return nil
}
