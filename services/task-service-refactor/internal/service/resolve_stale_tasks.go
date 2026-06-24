package service

import (
	"context"
	"fmt"
	"time"

	"task-service-refactor/internal/contextkeys"
	"task-service-refactor/internal/service/outgoingport"
)

func (s *TaskService) ResolveStaleTasks(ctx context.Context, thresholdDuration time.Duration) (int, error) {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component": "TaskService",
		"method":    "ResolveStaleTasks",
	})

	thresholdTime := time.Now().UTC().Add(-thresholdDuration)

	staleTasks, err := s.repo.FindStaleTasks(ctx, thresholdTime)
	if err != nil {
		logger.Error(ctx, "Failed to find stale tasks", err, nil)
		return 0, fmt.Errorf("failed to find stale tasks: %w", err)
	}

	if len(staleTasks) == 0 {
		return 0, nil
	}

	var resolvedCount int

	for _, task := range staleTasks {
	
		if err := task.ResolveIfStale(); err != nil {
			logger.Error(ctx, "Domain rejected stale resolution", err, outgoingport.Fields{"task_id": task.ID()})
			continue 
		}

		if err := s.repo.Update(ctx, task); err != nil {
			logger.Error(ctx, "Failed to update resolved task in db", err, outgoingport.Fields{"task_id": task.ID()})
			continue
		}

		resolvedCount++

		// Уведомляем клиента о смене статуса
		s.notifier.NotifyTaskUpdated(ctx, task)

		logger.Info(ctx, "Stale task resolved by watchdog", outgoingport.Fields{
			"task_id":    task.ID().String(),
			"new_status": task.Status().String(),
		})
	}

	return resolvedCount, nil
}
