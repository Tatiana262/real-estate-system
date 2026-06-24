package service

import (
	"context"

	"actualization-service-refactor/internal/contextkeys"
	"actualization-service-refactor/internal/domain/valueobject"
	"actualization-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

func (s *CampaignService) ActualizeObject(ctx context.Context, userID uuid.UUID, objectID uuid.UUID) (id *uuid.UUID, err error) {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component": "CampaignService",
		"method":    "ActualizeObject",
		"user_id": userID.String(),
		"object_id": objectID.String(),
	})

	taskID, errReg := s.taskClient.RegisterTask(ctx, userID, nil, &objectID, false)
	if errReg != nil {
		logger.Error(ctx, "Task-service registration failed", errReg, nil)
		return nil, errReg
	}

	taskLogger := logger.WithFields(outgoingport.Fields{
		"task_id": taskID,
	})
	ctx = contextkeys.ContextWithLogger(ctx, taskLogger)

	defer func() {
		if err != nil {
			taskLogger.Error(ctx, "Executing object actualization failed, rolling back task in task-service", err, nil)
			if rollbackErr := s.taskClient.RecordTaskFailure(ctx, userID, taskID); rollbackErr != nil {
				taskLogger.Error(ctx, "Task-service rolling back task failed", rollbackErr, nil)
			}
		}
	}()

	objects, err := s.storageClient.GetObjectsById(ctx, objectID)
	if err != nil {
		logger.Error(ctx, "Failed to get objects from storage-service", err, nil)
		return nil, err
	}

	totalTasks := len(objects)

	err = s.taskTotalPublisher.PublishTotal(ctx, taskID, totalTasks)
	if err != nil {
		logger.Error(ctx, "Failed to publish task expectation count", err, nil)
		return nil, err
	}

	logger.Info(ctx, "Found tasks to actualize", outgoingport.Fields{
		"total_tasks": totalTasks,
	})

	// Публикуем каждую ссылку в RabbitMQ
	for _, obj := range objects {
		err := s.linksPublisher.PublishLinkTask(ctx, taskID, obj, valueobject.StrategyActualizeOne)
		if err != nil {
			// Если брокер упал посреди цикла, мы логируем ошибку.
			logger.Error(ctx, "Failed to publish link", err, outgoingport.Fields{
				"link": obj.Link,
			})
		}
	}

	logger.Info(ctx, "Object actualization process started successfully", nil)

	return &taskID, nil
}
