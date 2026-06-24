package scheduler

import (
	"context"
	"time"

	"task-service-refactor/internal/adapters/incomingport"
	"task-service-refactor/internal/contextkeys"
	"task-service-refactor/internal/service/outgoingport" // Для интерфейса логгера

	"github.com/google/uuid"
)

// WatchdogWorker — адаптер для фоновой очистки "зависших" задач
type Worker struct {
	service        incomingport.StaleTasksProcessor
	logger         outgoingport.LoggerPort
	tickInterval   time.Duration // Как часто проверять базу (напр. каждые 5 минут)
	processTimeout time.Duration // Лимит времени на один цикл очистки
	staleThreshold time.Duration // Сколько задача может не обновляться, прежде чем станет "протухшей"
	isRunning      bool
}

func NewWorker(
	service incomingport.StaleTasksProcessor,
	log outgoingport.LoggerPort,
	interval time.Duration,
	staleAfter time.Duration,
) *Worker {
	return &Worker{
		service:        service,
		logger:         log.WithFields(outgoingport.Fields{"component": "worker"}),
		tickInterval:   interval,
		staleThreshold: staleAfter,
		processTimeout: 2 * time.Minute, // Очистка обычно проходит быстро
	}
}

// Start запускает цикл наблюдения. Вызывать в отдельной горутине: go worker.Start(ctx)
func (w *Worker) Start(ctx context.Context) {
	w.logger.Info(ctx, "Scheduler worker started", outgoingport.Fields{
		"check_interval":  w.tickInterval.String(),
		"stale_threshold": w.staleThreshold.String(),
	})


	ticker := time.NewTicker(w.tickInterval)
	defer ticker.Stop()

	// Первый запуск при старте приложения
	w.runTick(ctx)

	for {
		select {
		case <-ctx.Done():
			w.logger.Info(ctx, "Scheduler worker stopping...", nil)
			return
		case <-ticker.C:
			w.runTick(ctx)
		}
	}
}

func (w *Worker) runTick(ctx context.Context) {
	traceID := uuid.New().String()
	coreLogger := w.logger.WithFields(outgoingport.Fields{
		"trace_id": traceID,
	})

	if w.isRunning {
		return
	}
	w.isRunning = true
	defer func() { w.isRunning = false }()

	// Используем WithoutCancel, чтобы "уборка" не прервалась на середине при выключении сервиса
	detachedCtx := context.WithoutCancel(ctx)
	tickCtx, cancel := context.WithTimeout(detachedCtx, w.processTimeout)
	defer cancel()

	tickCtx = contextkeys.ContextWithTraceID(tickCtx, traceID)
	tickCtx = contextkeys.ContextWithLogger(tickCtx, coreLogger)

	coreLogger.Debug(tickCtx, "Starting stale tasks cleanup cycle", nil)

	// Вызываем метод сервиса для очистки
	// Нам нужно будет добавить этот метод в TaskService
	count, err := w.service.ResolveStaleTasks(tickCtx, w.staleThreshold)
	if err != nil {
		coreLogger.Error(tickCtx, "Failed to cleanup stale tasks", err, nil)
		return
	}

	if count > 0 {
		coreLogger.Info(tickCtx, "Successfully cleaned up stale tasks", outgoingport.Fields{
			"cleaned_count": count,
		})
	}
}
