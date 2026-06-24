package service

import (
	"context"
	"task-service-refactor/internal/adapters/incomingport"
	"task-service-refactor/internal/contextkeys"
	"task-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

func (s *TaskService) ProcessProgressBatch(ctx context.Context, items []incomingport.ProgressBatchItem) map[uuid.UUID]error {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component": "TaskService",
		"method":    "ProcessProgressBatch",
	})
	
	failedMap := make(map[uuid.UUID]error)

	for _, item := range items {
		itemLogger := logger.WithFields(outgoingport.Fields{
			"task_id": item.TaskID,
			"trace_id": item.TraceID,
			"new": item.New,
			"updated": item.Updated,
			"pinged": item.Pinged,
			"errors": item.Errors,
		})
		// Получаем агрегат
		task, err := s.repo.GetByID(ctx, item.TaskID)
		if err != nil {
			itemLogger.Error(ctx, "Fail to get task by id", err, nil)
			failedMap[item.TaskID] = err
			continue 
		}

		err = task.IncrementProgress(item.New, item.Updated, item.Pinged, item.Errors)
		if err != nil {
			itemLogger.Error(ctx, "Fail to increment progress", err, nil)
			failedMap[item.TaskID] = err
			continue
		}

		// Сохраняем в базу
		err = s.repo.Update(ctx, task)
		if err != nil {
			itemLogger.Error(ctx, "Fail to update task", err, nil)
			failedMap[item.TaskID] = err
			continue
		}

		// Если всё успешно, пушим обновление в SSE
		s.notifier.NotifyTaskUpdated(ctx, task)
	}

	return failedMap
}
