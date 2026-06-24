package app

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"real-estate-system/pkg/mongodb"
	"real-estate-system/pkg/rabbitmq/rabbitmq_common"
	"real-estate-system/pkg/rabbitmq/rabbitmq_consumer"
	"real-estate-system/pkg/rabbitmq/rabbitmq_producer"
	"strings"
	"sync"
	"syscall"
	"time"

	"datalake-service/internal/adapters/incomingport"
	"datalake-service/internal/adapters/logger"
	mongodbadapter "datalake-service/internal/adapters/mongodb"
	"datalake-service/internal/adapters/rabbitmq"
	"datalake-service/internal/adapters/rabbitmq/listingconsumer"
	"datalake-service/internal/adapters/rabbitmq/publisher"
	"datalake-service/internal/config"
	"datalake-service/internal/service"
	"datalake-service/internal/service/outgoingport"
)

const mongoConnectTimeout = 10 * time.Second

type App struct {
	mongoClient   *mongodb.Client
	connManager   *rabbitmq_common.ConnectionManager
	eventProducer *rabbitmq_producer.Publisher
	logger        outgoingport.LoggerPort

	listingProcessor incomingport.EventListenerPort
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

	dbCtx, dbCancel := context.WithTimeout(context.Background(), mongoConnectTimeout)
	defer dbCancel()
	mongoClient, err := mongodb.NewClient(dbCtx, cfg.Database.DSN(), cfg.Database.Name)
	if err != nil {
		connManager.Close()
		appLogger.Error(context.Background(), "Failed to connect to MongoDB", err, nil)
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}
	appLogger.Debug(context.Background(), "Successfully connected to MongoDB!", nil)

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
		mongoClient.Close(context.Background())
		appLogger.Error(context.Background(), "Failed to create event producer", err, outgoingport.Fields{"url": cfg.Rabbitmq.DSN()})
		return nil, fmt.Errorf("failed to create event producer: %w", err)
	}
	appLogger.Debug(context.Background(), "RabbitMQ Event Producer initialized.", nil)

	rabbitmqPublisher := publisher.NewRabbitMQPublisher(eventProducer, rabbitmq.RoutingKeyRecomputeTask, 
		rabbitmq.RoutingKeyAttributesOnlyTask, rabbitmq.RoutingKeySkipTask)
	mongoRepo, err := mongodbadapter.NewMongoAdapter(mongoClient, cfg.Database.CollectionName)
	if err != nil {
		connManager.Close()
		mongoClient.Close(context.Background())
		eventProducer.Close()
		appLogger.Error(context.Background(), "Failed to create MongoDB adapter", err, nil)
		return nil, fmt.Errorf("failed to create MongoDB adapter: %w", err)
	}

	processListingService := service.NewProcessListingService(mongoRepo, rabbitmqPublisher)

	// инициализация входящих адаптеров
	listingsConsumerCfg := rabbitmq_consumer.ConsumerConfig{
		Config:              rabbitmq_common.Config{URL: cfg.Rabbitmq.DSN()},
		QueueName:           rabbitmq.QueueRawListings,
		RoutingKeyForBind:   rabbitmq.RoutingKeyListings,
		ExchangeNameForBind: rabbitmq.MainExchange,
		PrefetchCount:       rabbitmq.PrefetchCountQueueRawListings,
		DurableQueue:        true,
		ConsumerTag:         "listing-processor-adapter",
		DeclareQueue:        true,

		EnableRetryMechanism: true,
		RetryExchange:        rabbitmq.RetryExchange,
		RetryQueue:           rabbitmq.WaitQueue,
		RetryTTL:             rabbitmq.RetryTTL,
		FinalDLXExchange:     rabbitmq.FinalDLXExchangeRawListings,
		FinalDLQ:             rabbitmq.FinalDLQRawListings,
		FinalDLQRoutingKey:   rabbitmq.FinalDLQRoutingKeyRawListings,
		MaxRetries:           rabbitmq.MaxRetriesQueueRawListings,
	}
	listingListener, err := listingconsumer.NewRabbitMQListingConsumerAdapter(listingsConsumerCfg, rabbitmq.BatchSizeQueueRawListingsConsumer,
		rabbitmq.BatchTimeoutQueueRawListingsConsumer, processListingService, baseLogger, connManager)
	if err != nil {
		connManager.Close()
		mongoClient.Close(context.Background())
		eventProducer.Close()
		appLogger.Error(context.Background(), "Failed to initialize Listing Events Listener", err, nil)
		return nil, err
	}

	return &App{
		mongoClient: mongoClient,
		connManager: connManager,
		eventProducer: eventProducer,
		logger:        appLogger,
		listingProcessor: listingListener,
	}, nil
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

		// Теперь безопасно закрываем ресурсы
		if a.listingProcessor != nil {
			if err := a.listingProcessor.Close(); err != nil {
				a.logger.Error(ctx, "Error closing link processor", err, nil)
			}
		}
		if a.eventProducer != nil {
			if err := a.eventProducer.Close(); err != nil {
				a.logger.Error(ctx, "Error closing event producer", err, nil)
			}
		}

		if a.connManager != nil {
			if err := a.connManager.Close(); err != nil {
				a.logger.Error(ctx, "Error closing RabbitMQ connection manager", err, nil)
			}
		}

		if a.mongoClient != nil {
			if err := a.mongoClient.Close(context.Background()); err != nil {
				a.logger.Error(ctx, "Error closing MongoDB connection", err, nil)
			}
		}

		a.logger.Info(ctx, "Application shut down gracefully.", nil)
	}()

	a.logger.Info(appCtx, "Application is starting...", nil)

	consumerErrors := make(chan error, 1)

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

	wg.Add(1)
	go startListener("Listing Events Listener", a.listingProcessor)

	// Ожидание сигнала на завершение или ошибки от одного из компонентов
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	a.logger.Debug(appCtx, "Application running. Waiting for signals or consumer error...", nil)
	select {
	case receivedSignal := <-quit:
		a.logger.Warn(appCtx, "Received signal, shutting down", outgoingport.Fields{"signal": receivedSignal.String()})
	case err := <-consumerErrors:
		a.logger.Error(appCtx, "A critical component failed, shutting down", err, nil)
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
