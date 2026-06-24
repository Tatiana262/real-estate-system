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
	"real-estate-system/pkg/rabbitmq/rabbitmq_producer"
	"strings"
	"sync"
	"syscall"
	"time"

	"storage-service-refactor/internal/adapters/grpcadapter"
	"storage-service-refactor/internal/adapters/postgres/cleaneradapter"
	"storage-service-refactor/internal/adapters/postgres/searchadapter"
	"storage-service-refactor/internal/adapters/postgres/storeadapter"
	"storage-service-refactor/internal/adapters/rabbitmq"
	"storage-service-refactor/internal/adapters/rabbitmq/pingconsumer"
	taskprogresspublisher "storage-service-refactor/internal/adapters/rabbitmq/task_progress_publisher.go"
	"storage-service-refactor/internal/adapters/rabbitmq/upsertconsumer"
	"storage-service-refactor/internal/adapters/rest"
	"storage-service-refactor/internal/contextkeys"
	"storage-service-refactor/internal/domain/domainservice"
	"storage-service-refactor/internal/service"

	"storage-service-refactor/internal/adapters/incomingport"
	"storage-service-refactor/internal/adapters/logger"
	"storage-service-refactor/internal/config"
	"storage-service-refactor/internal/service/outgoingport"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/robfig/cron/v3"
)

type App struct {
	config      *config.Config
	dbPool      *pgxpool.Pool
	connManager *rabbitmq_common.ConnectionManager
	logger      outgoingport.LoggerPort

	upsertProcessor incomingport.EventListenerPort
	pingProcessor   incomingport.EventListenerPort

	apiServer  *rest.Server
	grpcServer *grpcadapter.GrpcServer

	cron *cron.Cron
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

	producerLogger := baseLogger.WithFields(outgoingport.Fields{"component": "rabbitmq_producer"})
	pkgLoggerBridge := rabbitmq.NewPkgLoggerBridge(producerLogger)

	connManagerLogger := baseLogger.WithFields(outgoingport.Fields{"component": "rabbitmq_conn_manager"})
	connManagerBridge := rabbitmq.NewPkgLoggerBridge(connManagerLogger)
	connManager, err := rabbitmq_common.GetManager(cfg.Rabbitmq.DSN(), connManagerBridge)
	if err != nil {
		appLogger.Error(context.Background(), "Failed to create connection manager", err, nil)
		return nil, fmt.Errorf("failed to create connection manager: %w", err)
	}
	appLogger.Debug(context.Background(), "RabbitMQ Connection Manager initialized.", nil)

	dbPool, err := postgres.NewClient(context.Background(), postgres.Config{DatabaseURL: cfg.Database.DSN(), PgvectorEnabled: true, MaxConns: cfg.Database.MaxConn})
	if err != nil {
		connManager.Close()
		appLogger.Error(context.Background(), "Failed to connect to PostgreSQL", err, nil)
		return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}
	appLogger.Debug(context.Background(), "Successfully connected to PostgreSQL pool!", nil)

	producerCfg := rabbitmq_producer.PublisherConfig{
		Config:                   rabbitmq_common.Config{URL: cfg.Rabbitmq.DSN()},
		ExchangeName:             rabbitmq.MainExchange,
		ExchangeType:             "direct",
		DurableExchange:          true,
		DeclareExchangeIfMissing: true,
		Logger:                   pkgLoggerBridge,
	}
	eventProducer, err := rabbitmq_producer.NewPublisher(producerCfg, connManager)
	if err != nil {
		connManager.Close()
		dbPool.Close()
		appLogger.Error(context.Background(), "Failed to create event producer", err, outgoingport.Fields{"url": cfg.Rabbitmq.DSN()})
		return nil, fmt.Errorf("failed to create event producer: %w", err)
	}
	appLogger.Debug(context.Background(), "RabbitMQ Event Producer initialized.", nil)

	progressPublisher := taskprogresspublisher.NewRabbitMQProgressPublisherAdapter(eventProducer, rabbitmq.RoutingKeyProgressProcessing)

	pgRepo, _ := storeadapter.NewStoreAdapter(dbPool)


	clusterMatcher := domainservice.NewClusterMatcher(pgRepo)
	upsertService := service.NewProcessUpsertService(pgRepo, clusterMatcher, pgRepo, progressPublisher)
	pingService := service.NewProcessPingService(pgRepo, progressPublisher)

	// инициализация входящих адаптеров
	upsertConsumerCfg := rabbitmq_consumer.ConsumerConfig{
		Config:              rabbitmq_common.Config{URL: cfg.Rabbitmq.DSN()},
		QueueName:           rabbitmq.QueueStoreObject,
		RoutingKeyForBind:   rabbitmq.RoutingKeyStoreObject,
		ExchangeNameForBind: rabbitmq.MainExchange,
		PrefetchCount:       rabbitmq.PrefetchCountQueueStoreObject,
		DurableQueue:        true,
		ConsumerTag:         "upsert-consumer-adapter",
		DeclareQueue:        true,

		EnableRetryMechanism: true,
		RetryExchange:        rabbitmq.RetryExchange,
		RetryQueue:           rabbitmq.WaitQueue,
		RetryTTL:             rabbitmq.RetryTTL,
		FinalDLXExchange:     rabbitmq.FinalDLXExchangeStoreObjects,
		FinalDLQ:             rabbitmq.FinalDLQStoreObjects,
		FinalDLQRoutingKey:   rabbitmq.FinalDLQRoutingKeyStoreObjects,
		MaxRetries:           rabbitmq.MaxRetriesQueueStoreObject,
	}
	upsertListener, err := upsertconsumer.NewRabbitMQUpsertConsumerAdapter(upsertConsumerCfg, rabbitmq.BatchSizeQueueStoreObjectConsumer,
		rabbitmq.BatchTimeoutQueueStoreObjectConsumer, upsertService, baseLogger, connManager)
	if err != nil {
		connManager.Close()
		dbPool.Close()
		appLogger.Error(context.Background(), "Failed to initialize Upsert Events Listener", err, nil)
		return nil, err
	}

	pingConsumerCfg := rabbitmq_consumer.ConsumerConfig{
		Config:              rabbitmq_common.Config{URL: cfg.Rabbitmq.DSN()},
		QueueName:           rabbitmq.QueuePingObject,
		RoutingKeyForBind:   rabbitmq.RoutingKeyPingObject,
		ExchangeNameForBind: rabbitmq.MainExchange,
		PrefetchCount:       rabbitmq.PrefetchCountQueuePingObject,
		DurableQueue:        true,
		ConsumerTag:         "task-processor-adapter",
		DeclareQueue:        true,

		EnableRetryMechanism: true,
		RetryExchange:        rabbitmq.RetryExchange,
		RetryQueue:           rabbitmq.WaitQueue,
		RetryTTL:             rabbitmq.RetryTTL,
		FinalDLXExchange:     rabbitmq.FinalDLXExchangePingObjects,
		FinalDLQ:             rabbitmq.FinalDLQPingObjects,
		FinalDLQRoutingKey:   rabbitmq.FinalDLQRoutingKeyPingObjects,

		MaxRetries: rabbitmq.MaxRetriesQueuePingObject,
	}
	pingListener, err := pingconsumer.NewRabbitMQPingConsumerAdapter(pingConsumerCfg, rabbitmq.BatchSizeQueuePingObjectConsumer,
		rabbitmq.BatchTimeoutQueuePingObjectConsumer, pingService, baseLogger, connManager)
	if err != nil {
		connManager.Close()
		dbPool.Close()
		upsertListener.Close()
		appLogger.Error(context.Background(), "Failed to initialize Search Events Listener", err, nil)
		return nil, err
	}

	// REST
	pgRepoSearch, _ := searchadapter.NewSearchAdapter(dbPool)
	searchListingsSvc := service.NewSearchService(pgRepoSearch)
	detailsSvc := service.NewGetListingService(pgRepoSearch)
	dictsSvc := service.NewGetDictsService(pgRepoSearch)
	favoritesSvc := service.NewFavoritesService(pgRepoSearch)

	searchHandler := rest.NewSearchListingsHandler(searchListingsSvc)
	listingHandler := rest.NewGetListingsDetailsHandler(detailsSvc)
	priceHandler := rest.NewGetPriceHistoryHandler(detailsSvc)
	dictsHandler := rest.NewGetDictsHandler(dictsSvc)
	favoritesHandler := rest.NewGetListingsByMasterIdsHandler(favoritesSvc)

	apiServer := rest.NewServer(cfg.HttpServer.Port, baseLogger, searchHandler, listingHandler, priceHandler, dictsHandler, favoritesHandler)
	appLogger.Debug(context.Background(), "REST API server configured.", nil)

	// gRPC
	actualizationSvc := service.NewActualizationService(pgRepoSearch)
	actualizationHand := grpcadapter.NewGetListingsHandler(actualizationSvc, favoritesSvc)
	grpcServer, err := grpcadapter.NewGrpcServer(cfg.GrpcServer.Port, actualizationHand, baseLogger)
	if err != nil {
		appLogger.Error(context.Background(), "failed to create grpc server", err, nil)
		return nil, fmt.Errorf("failed to create grpc server: %w", err)
	}

	// CRON
	cleanupRepo, _ := cleaneradapter.NewCleanerAdapter(dbPool)
	cleanupSvc := service.NewCleanupService(cleanupRepo, 30)

	// Создаем новый планировщик
	c := cron.New()

	// каждый день в 03:00 ночи
	// Формат: Минута Час День Месяц ДеньНедели
	_, err = c.AddFunc("0 3 * * *", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		ctx = contextkeys.ContextWithLogger(ctx, baseLogger.WithFields(outgoingport.Fields{"component": "cron"}))
		_ = cleanupSvc.CleanOldArchivedListings(ctx)
	})

	if err != nil {
		baseLogger.Error(context.Background(), "Failed to schedule cron job", err, nil)
	} else {
		c.Start() // Запускаем фоновый планировщик
		baseLogger.Info(context.Background(), "Cron scheduler started", nil)
	}

	application := &App{
		config:      cfg,
		dbPool:      dbPool,
		connManager: connManager,
		logger:      appLogger,

		upsertProcessor: upsertListener,
		pingProcessor:   pingListener,

		apiServer:  apiServer,
		grpcServer: grpcServer,

		cron: c,
	}

	return application, nil
}

func (a *App) Run() error {
	appCtx, cancelApp := context.WithCancel(context.Background())

	// Используем WaitGroup для ожидания завершения всех фоновых задач
	var wg sync.WaitGroup

	defer func() {
		ctx := context.Background()
		a.logger.Debug(ctx, "Shutdown sequence initiated...", nil)

		// Ждем завершения всех запущенных горутин (слушателей)
		a.logger.Debug(ctx, "Waiting for background processes to finish...", nil)
		wg.Wait()
		a.logger.Debug(ctx, "All background processes finished.", nil)

		if a.cron != nil {
			a.cron.Stop()
		}

		if a.apiServer != nil {
			if err := a.apiServer.Stop(context.Background()); err != nil {
				a.logger.Error(ctx, "Error during API server shutdown", err, nil)
			}
		}

		if a.grpcServer != nil {
			if err := a.grpcServer.Stop(context.Background()); err != nil {
				a.logger.Error(ctx, "Error during gRPC server shutdown", err, nil)
			}
		}

		// Теперь безопасно закрываем ресурсы
		if a.upsertProcessor != nil {
			if err := a.upsertProcessor.Close(); err != nil {
				a.logger.Error(ctx, "Error closing upsert processor", err, nil)
			}
		}
		if a.pingProcessor != nil {
			if err := a.pingProcessor.Close(); err != nil {
				a.logger.Error(ctx, "Error closing ping processor", err, nil)
			}
		}

		if a.connManager != nil {
			if err := a.connManager.Close(); err != nil {
				a.logger.Error(ctx, "Error closing RabbitMQ connection manager", err, nil)
			}
		}

		if a.dbPool != nil {
			a.dbPool.Close()
			a.logger.Debug(ctx, "PostgreSQL pool closed.", nil)
		}

		a.logger.Info(ctx, "Application shut down gracefully.", nil)
	}()

	a.logger.Info(appCtx, "Application is starting...", nil)

	consumerErrors := make(chan error, 2)
	serverErrors := make(chan error, 2)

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

	wg.Add(2)
	go startListener("Link Events Listener", a.upsertProcessor)
	go startListener("Task Events Listener", a.pingProcessor)

	go func() {
		if err := a.apiServer.Start(appCtx); err != nil && err != http.ErrServerClosed {
			serverErrors <- fmt.Errorf("failed to start HTTP server: %w", err)
		}
	}()

	go func() {
		a.logger.Info(appCtx, "gRPC server is starting", outgoingport.Fields{"port": a.config.GrpcServer.Port})
		if err := a.grpcServer.Start(); err != nil {
			serverErrors <- err
		}
	}()

	// Ожидание сигнала на завершение или ошибки от одного из компонентов
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	a.logger.Debug(appCtx, "Application running. Waiting for signals or consumer error...", nil)
	select {
	case receivedSignal := <-quit:
		a.logger.Warn(appCtx, "Received signal, shutting down", outgoingport.Fields{"signal": receivedSignal.String()})
	case err := <-consumerErrors:
		a.logger.Error(appCtx, "Consumer error, shutting down", err, nil)
	case err := <-serverErrors:
		a.logger.Error(appCtx, "Server error, shutting down", err, nil)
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
