package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"real-estate-system/pkg/postgres"
	"real-estate-system/pkg/rabbitmq/rabbitmq_common"
	"real-estate-system/pkg/rabbitmq/rabbitmq_consumer"
	"strings"
	"sync"
	"syscall"
	"time"

	"task-service-refactor/internal/adapters/incomingport"
	"task-service-refactor/internal/adapters/logger"
	postgresadapter "task-service-refactor/internal/adapters/postgres"
	"task-service-refactor/internal/adapters/rabbitmq"
	deletionconsumer "task-service-refactor/internal/adapters/rabbitmq/deletion_consumer"
	expectedcountconsumer "task-service-refactor/internal/adapters/rabbitmq/expected_count_consumer"
	progressconsumer "task-service-refactor/internal/adapters/rabbitmq/progress_consumer"
	"task-service-refactor/internal/adapters/rest"
	"task-service-refactor/internal/adapters/scheduler"
	"task-service-refactor/internal/config"
	"task-service-refactor/internal/service"
	"task-service-refactor/internal/service/outgoingport"

	"github.com/jackc/pgx/v5/pgxpool"
)

type App struct {
	// config        *config.Config
	dbPool      *pgxpool.Pool
	connManager *rabbitmq_common.ConnectionManager
	logger      outgoingport.LoggerPort

	expectationsProcessor incomingport.EventListenerPort
	progressProcessor     incomingport.EventListenerPort
	deletionProcessor      incomingport.EventListenerPort

	apiServer *rest.Server
	worker    *scheduler.Worker
}

func NewApp(cfg *config.Config) (*App, error) {
	slogCfg := logger.SlogConfig{
		Level:    parseLogLevel(cfg.StdLogger.Level),
		IsJSON:   cfg.StdLogger.IsJson, // текстовый формат
		UseColor: cfg.StdLogger.UseColor,
	}
	baseLogger := logger.NewSlogAdapter(slogCfg).WithFields(outgoingport.Fields{
		"service_name": cfg.App.Name,
	})
	appLogger := baseLogger.WithFields(outgoingport.Fields{"component": "app"})

	connManagerLogger := baseLogger.WithFields(outgoingport.Fields{"component": "rabbitmq_conn_manager"})
	connManagerBridge := rabbitmq.NewPkgLoggerBridge(connManagerLogger)
	connManager, err := rabbitmq_common.GetManager(cfg.Rabbitmq.DSN(), connManagerBridge)
	if err != nil {
		appLogger.Error(context.Background(), "Failed to create connection manager", err, nil)
		return nil, fmt.Errorf("failed to create connection manager: %w", err)
	}
	appLogger.Debug(context.Background(), "RabbitMQ Connection Manager initialized.", nil)

	dbPool, err := postgres.NewClient(context.Background(), postgres.Config{DatabaseURL: cfg.Database.DSN(), MaxConns: cfg.Database.MaxConn})
	if err != nil {
		connManager.Close()
		appLogger.Error(context.Background(), "Failed to connect to PostgreSQL", err, nil)
		return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}
	appLogger.Debug(context.Background(), "Successfully connected to PostgreSQL pool!", nil)

	pgRepo, _ := postgresadapter.NewTaskRepository(dbPool)

	notifier := rest.NewSSENotifier(baseLogger)
	taskService := service.NewTaskService(pgRepo, notifier)

	// инициализация входящих адаптеров
	expectationsConsumerCfg := rabbitmq_consumer.ConsumerConfig{
		Config:              rabbitmq_common.Config{URL: cfg.Rabbitmq.DSN()},
		QueueName:           rabbitmq.QueueExpectationsProcessing,
		RoutingKeyForBind:   rabbitmq.RoutingKeyExpectationsProcessing,
		ExchangeNameForBind: rabbitmq.MainExchange,
		PrefetchCount:       rabbitmq.PrefetchCountQueueExpectationsProcessing,
		DurableQueue:        true,
		ConsumerTag:         "expectations-processor-adapter",
		DeclareQueue:        true,

		EnableRetryMechanism: true,
		RetryExchange:        rabbitmq.RetryExchange,
		RetryQueue:           rabbitmq.WaitQueue,
		RetryTTL:             rabbitmq.RetryTTL,
		FinalDLXExchange:     rabbitmq.FinalDLXExchangeExpectationsProcessing,
		FinalDLQ:             rabbitmq.FinalDLQExpectationsProcessing,
		FinalDLQRoutingKey:   rabbitmq.FinalDLQRoutingKeyExpectationsProcessing,
		MaxRetries:           rabbitmq.MaxRetriesQueueExpectationsProcessing,
	}
	expectationsListener, err := expectedcountconsumer.NewRabbitMQExpectedItemsConsumerAdapter(expectationsConsumerCfg, rabbitmq.BatchSizeQueueExpectationsProcessing,
		rabbitmq.BatchTimeoutQueueExpectationsProcessing, taskService, baseLogger, connManager)
	if err != nil {
		connManager.Close()
		dbPool.Close()
		appLogger.Error(context.Background(), "Failed to initialize Expectations Events Listener", err, nil)
		return nil, err
	}

	progressConsumerCfg := rabbitmq_consumer.ConsumerConfig{
		Config:              rabbitmq_common.Config{URL: cfg.Rabbitmq.DSN()},
		QueueName:           rabbitmq.QueueProgressProcessing,
		RoutingKeyForBind:   rabbitmq.RoutingKeyProgressProcessing,
		ExchangeNameForBind: rabbitmq.MainExchange,
		PrefetchCount:       rabbitmq.PrefetchCountQueueProgressProcessing,
		DurableQueue:        true,
		ConsumerTag:         "progress-processor-adapter",
		DeclareQueue:        true,

		EnableRetryMechanism: true,
		RetryExchange:        rabbitmq.RetryExchange,
		RetryQueue:           rabbitmq.WaitQueue,
		RetryTTL:             rabbitmq.RetryTTL,
		FinalDLXExchange:     rabbitmq.FinalDLXExchangeProgressProcessing,
		FinalDLQ:             rabbitmq.FinalDLQProgressProcessing,
		FinalDLQRoutingKey:   rabbitmq.FinalDLQRoutingKeyProgressProcessing,

		MaxRetries: rabbitmq.MaxRetriesQueueProgressProcessing,
	}
	progressListener, err := progressconsumer.NewRabbitMQProgressConsumerAdapter(progressConsumerCfg, rabbitmq.BatchSizeQueueProgressProcessing,
		rabbitmq.BatchTimeoutQueueProgressProcessing, taskService, baseLogger, connManager)
	if err != nil {
		connManager.Close()
		dbPool.Close()
		expectationsListener.Close()
		appLogger.Error(context.Background(), "Failed to initialize Progress Events Listener", err, nil)
		return nil, err
	}

	deletionConsumerCfg := rabbitmq_consumer.ConsumerConfig{
		Config:              rabbitmq_common.Config{URL: cfg.Rabbitmq.DSN()},
		QueueName:           rabbitmq.QueueDeletionProcessing,
		RoutingKeyForBind:   rabbitmq.RoutingKeyDeletionProcessing,
		ExchangeNameForBind: rabbitmq.MainExchange,
		PrefetchCount:       rabbitmq.PrefetchCountQueueDeletionProcessing,
		DurableQueue:        true,
		ConsumerTag:         "deletion-processor-adapter",
		DeclareQueue:        true,

		EnableRetryMechanism: true,
		RetryExchange:        rabbitmq.RetryExchange,
		RetryQueue:           rabbitmq.WaitQueue,
		RetryTTL:             rabbitmq.RetryTTL,
		FinalDLXExchange:     rabbitmq.FinalDLXExchangeDeletionProcessing,
		FinalDLQ:             rabbitmq.FinalDLQDeletionProcessing,
		FinalDLQRoutingKey:   rabbitmq.FinalDLQRoutingKeyDeletionProcessing,

		MaxRetries: rabbitmq.MaxRetriesQueueDeletionProcessing,
	}
	deletionListener, err := deletionconsumer.NewRabbitMQDeletionConsumerAdapter(deletionConsumerCfg, taskService, baseLogger, connManager)
	if err != nil {
		connManager.Close()
		dbPool.Close()
		expectationsListener.Close()
		progressListener.Close()
		appLogger.Error(context.Background(), "Failed to initialize Deletion Events Listener", err, nil)
		return nil, err
	}

	taskHandl := rest.NewTaskHandler(taskService, taskService, taskService, taskService, taskService, taskService, taskService, notifier)

	// REST
	apiServer := rest.NewServer(cfg.HttpServer.Port, taskHandl, baseLogger)

	// worker
	worker := scheduler.NewWorker(taskService, baseLogger, 30*time.Second, 1*time.Hour)

	application := &App{
		// config:        cfg,
		dbPool:      dbPool,
		connManager: connManager,
		logger:      appLogger,

		expectationsProcessor: expectationsListener,
		progressProcessor:     progressListener,
		deletionProcessor: deletionListener,

		apiServer: apiServer,
		worker:    worker,
	}

	return application, nil
}

func (a *App) Run() error {
	appCtx, cancelApp := context.WithCancel(context.Background())

	// Используем WaitGroup для ожидания завершения всех фоновых задач
	var wg sync.WaitGroup

	defer func() {
		shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancelShutdown()

		a.logger.Debug(shutdownCtx, "Shutdown sequence initiated...", nil)

		if a.apiServer != nil {
			if err := a.apiServer.Stop(shutdownCtx); err != nil {
				a.logger.Error(shutdownCtx, "Error during API server shutdown", err, nil)
			}
		}

		// Ждем завершения всех запущенных горутин (слушателей)
		a.logger.Debug(shutdownCtx, "Waiting for background processes to finish...", nil)

		c := make(chan struct{})
		go func() {
			defer close(c)
			wg.Wait()
		}()
		select {
		case <-c:
			a.logger.Debug(shutdownCtx, "All background processes finished gracefully.", nil)
		case <-shutdownCtx.Done():
			a.logger.Warn(shutdownCtx, "Shutdown timeout exceeded! Forcing stop.", nil)
		}

		// Теперь безопасно закрываем ресурсы
		if a.expectationsProcessor != nil {
			if err := a.expectationsProcessor.Close(); err != nil {
				a.logger.Error(shutdownCtx, "Error closing expectations processor", err, nil)
			}
		}
		if a.progressProcessor != nil {
			if err := a.progressProcessor.Close(); err != nil {
				a.logger.Error(shutdownCtx, "Error closing progress processor", err, nil)
			}
		}
		if a.deletionProcessor != nil {
			if err := a.deletionProcessor.Close(); err != nil {
				a.logger.Error(shutdownCtx, "Error closing deletion processor", err, nil)
			}
		}
	
		if a.connManager != nil {
			if err := a.connManager.Close(); err != nil {
				a.logger.Error(shutdownCtx, "Error closing RabbitMQ connection manager", err, nil)
			}
		}

		if a.dbPool != nil {
			a.dbPool.Close()
			a.logger.Debug(shutdownCtx, "PostgreSQL pool closed.", nil)
		}

		a.logger.Info(shutdownCtx, "Application shut down gracefully.", nil)
	}()

	a.logger.Info(appCtx, "Application is starting...", nil)

	consumerErrors := make(chan error, 3)

	// Функция-хелпер для запуска слушателей
	startListener := func(name string, listener incomingport.EventListenerPort) {
		defer wg.Done()
		listenerLogger := a.logger.WithFields(outgoingport.Fields{"listener_name": name})
		listenerLogger.Debug(appCtx, "Starting listener...", nil)

		if err := listener.Start(appCtx); err != nil {
			listenerLogger.Error(appCtx, "Listener stopped with an unexpected error", err, nil)
			consumerErrors <- fmt.Errorf("%s error: %w", name, err)
		} else {
			listenerLogger.Debug(appCtx, "Listener stopped gracefully due to context cancellation.", nil)
		}
	}

	wg.Add(3)
	go startListener("Expectations Listener", a.expectationsProcessor)
	go startListener("Progress Listener", a.progressProcessor)
	go startListener("Deletion Listener", a.deletionProcessor)

	serverErrors := make(chan error, 1)
	go func() {
		if err := a.apiServer.Start(appCtx); err != nil && err != http.ErrServerClosed {
			serverErrors <- fmt.Errorf("failed to start HTTP server: %w", err)
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done() // Скажет главному потоку, что воркер полностью остановился
		a.worker.Start(appCtx) 
	}()

	// Ожидание сигнала на завершение или ошибки от одного из компонентов
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	a.logger.Debug(appCtx, "Application running. Waiting for signals or consumer error...", nil)
	select {
	case receivedSignal := <-quit:
		a.logger.Warn(appCtx, "Received signal, shutting down", outgoingport.Fields{"signal": receivedSignal.String()})
	case err := <-consumerErrors:
		a.logger.Error(appCtx, "Consumer component failed, shutting down", err, nil)
	case err := <-serverErrors:
		a.logger.Error(appCtx, "Server component failed, shutting down", err, nil)
	case <-appCtx.Done():
		a.logger.Warn(appCtx, "Context was cancelled unexpectedly, shutting down", nil)
	}

	// Инициируем graceful shutdown, отменяя главный контекст
	cancelApp()

	return nil
}

func parseLogLevel(levelStr string) slog.Level {
	switch strings.ToLower(levelStr) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		// Возвращаем безопасное значение по умолчанию и логируем предупреждение
		fmt.Printf("Warning: Unknown log level '%s'. Defaulting to 'info'.", levelStr)
		return slog.LevelInfo
	}
}
