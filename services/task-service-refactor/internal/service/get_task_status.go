package service

import (
	"context"
	"fmt"

	"task-service-refactor/internal/contextkeys"
	"task-service-refactor/internal/domain/aggregate"
	"task-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

func (s *TaskService) GetTaskStatus(ctx context.Context, id uuid.UUID) (*aggregate.Task, error) {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component": "TaskService",
		"method":    "GetTaskStatus",
		"task_id":   id.String(),
	})

	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		logger.Error(ctx, "Fail to get task by id", err, nil)
		return nil, fmt.Errorf("fail to get task by id: %w", err)
	}
	
	return task, nil
}
