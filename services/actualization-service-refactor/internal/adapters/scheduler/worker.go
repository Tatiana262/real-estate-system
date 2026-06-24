package scheduler

import (
	"context"
	"time"

	"actualization-service-refactor/internal/adapters/incomingport"
	"actualization-service-refactor/internal/contextkeys"
	"actualization-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

type Worker struct {
	service        incomingport.ScheduledRunsProcessor
	tickInterval   time.Duration
	processTimeout time.Duration
	isRunning      bool
	logger outgoingport.LoggerPort
}

func NewWorker(service incomingport.ScheduledRunsProcessor, interval time.Duration, baseLogger outgoingport.LoggerPort) *Worker {
	return &Worker{
		service:        service,
		tickInterval:   interval,
		processTimeout: 5 * time.Minute,
		logger: baseLogger,
	}
}

// Start запускает бесконечный цикл.
// Функция блокирующая, поэтому ее нужно вызывать через горутину (go worker.Start(ctx))
func (w *Worker) Start(ctx context.Context) {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component": "worker",
		"method":    "start",
		"interval":  w.tickInterval,
	})

	ticker := time.NewTicker(w.tickInterval)
	defer ticker.Stop()

	logger.Info(ctx, "Scheduler worker started", nil)

	w.runTickSafe(ctx)

	for {
		select {
		case <-ctx.Done(): // Graceful Shutdown
			logger.Info(ctx, "Scheduler worker stopped", nil)
			return

		case <-ticker.C: // Просыпаемся по таймеру
			w.runTickSafe(ctx)
		}
	}
}

func (w *Worker) runTickSafe(ctx context.Context) {
	traceID := uuid.New().String()
	coreLogger := w.logger.WithFields(outgoingport.Fields{
		"trace_id": traceID,
	})

	if w.isRunning {
		coreLogger.Debug(ctx, "Previous tick is still running, skipping this tick", nil)
		return
	}

	w.isRunning = true
	defer func() { w.isRunning = false }()

	detachedCtx := context.WithoutCancel(ctx)
	tickCtx, cancel := context.WithTimeout(detachedCtx, w.processTimeout)
	defer cancel()

	
	tickCtx = contextkeys.ContextWithTraceID(tickCtx, traceID)
	tickCtx = contextkeys.ContextWithLogger(tickCtx, coreLogger)

	err := w.service.ProcessScheduledRuns(tickCtx)
	if err != nil {
		coreLogger.Error(tickCtx, "Failed to process scheduled runs", err, nil)
	}
}
