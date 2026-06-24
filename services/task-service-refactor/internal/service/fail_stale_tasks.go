package service

// import (
// 	"context"
// 	"fmt"
// 	"task-service-refactor/internal/contextkeys"
// 	"task-service-refactor/internal/service/outgoingport"
// 	"time"
// )

// // лучше уведомлять в SSE
// func (s *TaskService) FailStaleTasks(ctx context.Context, thresholdDuration time.Duration) (int, error) {
// 	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
// 		"component": "TaskService",
// 		"method":    "FailStaleTasks",
// 	})
		
// 	thresholdTime := time.Now().UTC().Add(-thresholdDuration)

// 	failedTasks, err := s.repo.FailStaleTasks(ctx, thresholdTime)
// 	if err != nil {
// 		logger.Error(ctx, "Fail to make stale tasks failed", err, nil) 
// 		return 0, fmt.Errorf("fail to make stale tasks failed: %w", err)
// 	}

// 	for _, task := range failedTasks {
//         s.notifier.NotifyTaskUpdated(ctx, task)
//     }

// 	return len(failedTasks), nil
// }