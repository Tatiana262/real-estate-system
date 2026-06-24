package service

import (
	"context"
	"fmt"

	"task-service-refactor/internal/contextkeys"
	"task-service-refactor/internal/domain/aggregate"
	"task-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

func (s *TaskService) GetUserTasks(ctx context.Context, userId uuid.UUID) ([]*aggregate.Task, error) {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component": "TaskService",
		"method":    "GetUserTasks",
		"user_id":   userId.String(),
	})

	tasks, err := s.repo.GetUserTasks(ctx, userId)
	if err != nil {
		logger.Error(ctx, "Fail to get user tasks", err, nil)
		return nil, fmt.Errorf("fail to get user tasks: %w", err)
	}

	return tasks, nil
}
