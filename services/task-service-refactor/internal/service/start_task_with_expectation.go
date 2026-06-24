package service

import (
	"context"

	"task-service-refactor/internal/adapters/incomingport"
	"task-service-refactor/internal/contextkeys"
	"task-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

// UpdateExpectedItems устанавливает, сколько объектов мы планируем обработать.
func (s *TaskService) StartTasksWithExpectation(ctx context.Context, items []incomingport.ExpectationsBatchItem) map[uuid.UUID]error {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component": "TaskService",
		"method":    "StartTasksWithExpectation",
	})
	
	failedMap := make(map[uuid.UUID]error)

	for _, item := range items {
		itemLogger := logger.WithFields(outgoingport.Fields{
			"task_id": item.TaskID,
			"expectations": item.ExpectedItems,
			"trace_id": item.TraceID,
		})
		// Получаем агрегат
		task, err := s.repo.GetByID(ctx, item.TaskID)
		if err != nil {
			itemLogger.Error(ctx, "Fail to get task by id", err, nil)
			failedMap[item.TaskID] = err
			continue
		}

		err = task.StartWithExpectation(item.ExpectedItems)
		if err != nil {
			itemLogger.Error(ctx, "Fail to start task with expectations", err, nil)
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

		// Уведомляем фронтенд об изменении статуса
		s.notifier.NotifyTaskUpdated(ctx, task)
	}

	return failedMap
}
