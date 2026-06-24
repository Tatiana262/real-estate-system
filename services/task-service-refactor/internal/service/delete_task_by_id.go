package service

import (
	"context"
	"fmt"
	"task-service-refactor/internal/contextkeys"
	"task-service-refactor/internal/domain/errorsx"
	"task-service-refactor/internal/domain/valueobject"
	"task-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

func (s *TaskService) DeleteTaskById(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component": "TaskService",
		"method":    "DeleteTaskById",
		"task_id":   id.String(),
	})

	
	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		logger.Error(ctx, "Fail to get task by id", err, nil)
		return fmt.Errorf("fail to get task by id: %w", err)
	}

	if task.UserID() != userID {
		return errorsx.ErrForbidden // Мапится в 403 Forbidden в вашем хендлере
	}

	if task.Status() == valueobject.StatusRunning {
		return errorsx.ErrCannotDeleteRunningTask // Мапится в 409 Conflict
	}

	err = s.repo.DeleteById(ctx, id)
	if err != nil {
		logger.Error(ctx, "Fail to delete task by id", err, nil)
		return fmt.Errorf("fail to delete task by id: %w", err)
	}

	return nil
}