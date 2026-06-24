package service

import (
	"context"
	"fmt"
	"task-service-refactor/internal/contextkeys"
	"task-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

func (s *TaskService) FailTask(ctx context.Context, id uuid.UUID) error {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component": "TaskService",
		"method":    "FailTask",
		"task_id":   id.String(),
	})

	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		logger.Error(ctx, "Fail to get task by id", err, nil)
		return fmt.Errorf("fail to get task by id: %w", err)
	}

	if err := task.Fail(); err != nil {
		logger.Error(ctx, "Fail to set failed status", err, nil)
		return err
	}

	if err := s.repo.Update(ctx, task); err != nil {
		logger.Error(ctx, "Fail to update task", err, nil)
		return fmt.Errorf("fail to update task: %w", err)
	}

	return nil
}
