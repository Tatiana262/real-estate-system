package app

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"real-estate-system/pkg/postgres"
	"real-estate-system/pkg/rabbitmq/rabbitmq_common"
	"real-estate-system/pkg/rabbitmq/rabbitmq_consumer"
	"real-estate-system/pkg/rabbitmq/rabbitmq_producer"
	"strings"
	"sync"
	"syscall"

	collyadapter "kufar-parser-service-refactor/internal/adapters/fetcher/colly_adapter"
	fallbackadapter "kufar-parser-service-refactor/internal/adapters/fetcher/fallback_adapter"
	proxyadapter "kufar-parser-service-refactor/internal/adapters/fetcher/proxy_adapter"
	"kufar-parser-service-refactor/internal/adapters/incomingport"
	"kufar-parser-service-refactor/internal/adapters/logger"
	postgresadapter "kufar-parser-service-refactor/internal/adapters/postgres"
	"kufar-parser-service-refactor/internal/adapters/rabbitmq"
	"kufar-parser-service-refactor/internal/adapters/rabbitmq/linkconsumer"
	"kufar-parser-service-refactor/internal/adapters/rabbitmq/publisher"
	"kufar-parser-service-refactor/internal/adapters/rabbitmq/taskconsumer"
	"kufar-parser-service-refactor/internal/adapters/rabbitmq/reporter"
	"kufar-parser-service-refactor/internal/config"
	"kufar-parser-service-refactor/internal/service"
	"kufar-parser-service-refactor/internal/service/outgoingport"
	"kufar-parser-service-refactor/migrations"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	amqp "github.com/rabbitmq/amqp091-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func RunMigrations(dbURL string) error {
	// 1. Настраиваем Goose на нашу встроенную файловую систему
	goose.SetBaseFS(migrations.FS)

	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("failed to set dialect: %w", err)
	}

	// 2. Открываем временное соединение через стандартный sql.DB,
	// используя драйвер "pgx", который мы зарегистрировали в импортах.
	db, err := sql.Open("pgx", dbURL)
	if err != nil {
		return fmt.Errorf("failed to open db for migrations: %w", err)
	}
	defer db.Close() // Обязательно закрываем после миграций

	// Проверяем, что база реально доступна
	if err := db.Ping(); err != nil {
		return fmt.Errorf("failed to ping db for migrations: %w", err)
	}

	// 3. Запускаем миграции
	if err := goose.Up(db, "."); err != nil {
		return fmt.Errorf("failed to apply migrations: %w", err)
	}

	return nil
}

type App struct {
	// config        *config.Config
	dbPool        *pgxpool.Pool
	connManager   *rabbitmq_common.ConnectionManager
	connGrpc      *grpc.ClientConn
	eventProducer *rabbitmq_producer.Publisher
	logger        outgoingport.LoggerPort

	linkProcessor incomingport.EventListenerPort
	taskProcessor incomingport.EventListenerPort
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

	if err := RunMigrations(cfg.Database.DSN()); err != nil {
		appLogger.Error(context.Background(), "Failed to run migrations", err, nil)
		return nil, fmt.Errorf("migrations failed: %w", err)
	}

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

	dbPool, err := postgres.NewClient(context.Background(), postgres.Config{DatabaseURL: cfg.Database.DSN(), MaxConns: cfg.Database.MaxConn})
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

	conn, err := grpc.NewClient(cfg.FetcherSvc.DSN(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		connManager.Close()
		eventProducer.Close()
		dbPool.Close()
		appLogger.Error(context.Background(), "Failed to create grpc client", err, nil)
		return nil, fmt.Errorf("failed to connect to create grpc client: %w", err)
	}

	proxyFetcherAdapter := proxyadapter.NewProxyFetcherAdapter(conn)
	collyFetcherAdapter, err := collyadapter.NewCollyFetcherAdapter()
	if err != nil {
		connManager.Close()
		eventProducer.Close()
		dbPool.Close()
		conn.Close()
		appLogger.Error(context.Background(), "Failed to initialize colly fetcher", err, nil)
		return nil, fmt.Errorf("failed to initialize colly fetcher: %w", err)
	}

	fallbackAdapter := fallbackadapter.NewFallbackAdapter(proxyFetcherAdapter, collyFetcherAdapter, baseLogger)

	pgRepo, _ := postgresadapter.NewPostgresAdapter(dbPool)
	rabbitmqPublisher := publisher.NewRabbitMQPublisher(eventProducer, rabbitmq.RoutingKeyLinkProcessing, rabbitmq.RoutingKeyListings)
	reporter := reporter.NewTaskExpectationsReporter(eventProducer, rabbitmq.RoutingKeyExpectationsProcessing)

	fetchLinksService := service.NewFetchLinksService(fallbackAdapter, rabbitmqPublisher, pgRepo, reporter)
	processLinkService := service.NewProcessLinkService(fallbackAdapter, rabbitmqPublisher)
	// orchestrateParsingService := service.NewOrchestrateParsingService(fetchLinksService, reporter)

	// инициализация входящих адаптеров
	linksConsumerCfg := rabbitmq_consumer.ConsumerConfig{
		Config:              rabbitmq_common.Config{URL: cfg.Rabbitmq.DSN()},
		QueueName:           rabbitmq.QueueLinkProcessing,
		RoutingKeyForBind:   rabbitmq.RoutingKeyLinkProcessing,
		ExchangeNameForBind: rabbitmq.MainExchange,
		PrefetchCount:       rabbitmq.PrefetchCountQueueLinkProcessing,
		DurableQueue:        true,
		ConsumerTag:         "link-processor-adapter",
		DeclareQueue:        true,
		QueueArgs: amqp.Table{
			"x-max-priority": int32(rabbitmq.MaxPriorityQueueLinkProcessing),
		},

		EnableRetryMechanism: true,
		RetryExchange:        rabbitmq.RetryExchange,
		RetryQueue:           rabbitmq.WaitQueue,
		RetryTTL:             rabbitmq.RetryTTL,
		FinalDLXExchange:     rabbitmq.FinalDLXExchangeLinkProcessing,
		FinalDLQ:             rabbitmq.FinalDLQLinkProcessing,
		FinalDLQRoutingKey:   rabbitmq.FinalDLQRoutingKeyLinkProcessing,
		MaxRetries:           rabbitmq.MaxRetriesQueueLinkProcessing,
	}
	linkListener, err := linkconsumer.NewRabbitMQLinkConsumerAdapter(linksConsumerCfg, processLinkService, baseLogger, connManager)
	if err != nil {
		connManager.Close()
		eventProducer.Close()
		dbPool.Close()
		conn.Close()
		appLogger.Error(context.Background(), "Failed to initialize Link Events Listener", err, nil)
		return nil, err
	}

	tasksConsumerCfg := rabbitmq_consumer.ConsumerConfig{
		Config:              rabbitmq_common.Config{URL: cfg.Rabbitmq.DSN()},
		QueueName:           rabbitmq.QueueTaskProcessing,
		RoutingKeyForBind:   rabbitmq.RoutingKeyTaskProcessing,
		ExchangeNameForBind: rabbitmq.MainExchange,
		PrefetchCount:       rabbitmq.PrefetchCountQueueTaskProcessing,
		DurableQueue:        true,
		ConsumerTag:         "task-processor-adapter",
		DeclareQueue:        true,

		EnableRetryMechanism: true,
		RetryExchange:        rabbitmq.RetryExchange,
		RetryQueue:           rabbitmq.WaitQueue,
		RetryTTL:             rabbitmq.RetryTTL,
		FinalDLXExchange:     rabbitmq.FinalDLXExchangeTaskProcessing,
		FinalDLQ:             rabbitmq.FinalDLQTaskProcessing,
		FinalDLQRoutingKey:   rabbitmq.FinalDLQRoutingKeyTaskProcessing,

		MaxRetries: rabbitmq.MaxRetriesQueueTaskProcessing,
	}
	taskListener, err := taskconsumer.NewRabbitMQTaskConsumerAdapter(tasksConsumerCfg, fetchLinksService, baseLogger, connManager)
	if err != nil {
		connManager.Close()
		eventProducer.Close()
		dbPool.Close()
		linkListener.Close()
		appLogger.Error(context.Background(), "Failed to initialize Search Events Listener", err, nil)
		return nil, err
	}

	application := &App{
		// config:        cfg,
		dbPool:        dbPool,
		connManager:   connManager,
		connGrpc:      conn,
		logger:        appLogger,
		eventProducer: eventProducer,

		linkProcessor: linkListener,
		taskProcessor: taskListener,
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

		// Теперь безопасно закрываем ресурсы
		if a.linkProcessor != nil {
			if err := a.linkProcessor.Close(); err != nil {
				a.logger.Error(ctx, "Error closing link processor", err, nil)
			}
		}
		if a.taskProcessor != nil {
			if err := a.taskProcessor.Close(); err != nil {
				a.logger.Error(ctx, "Error closing task processor", err, nil)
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

		if a.dbPool != nil {
			a.dbPool.Close()
			a.logger.Debug(ctx, "PostgreSQL pool closed.", nil)
		}

		if a.connGrpc != nil {
			if err := a.connGrpc.Close(); err != nil {
				a.logger.Error(ctx, "Error closing grpc connection", err, nil)
			}
		}

		a.logger.Info(ctx, "Application shut down gracefully.", nil)
	}()

	a.logger.Info(appCtx, "Application is starting...", nil)

	consumerErrors := make(chan error, 2)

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
	go startListener("Link Events Listener", a.linkProcessor)
	go startListener("Task Events Listener", a.taskProcessor)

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
