package app

import (
	"actualization-service-refactor/internal/adapters/logger"
	postgresadapter "actualization-service-refactor/internal/adapters/postgres"
	deletionpublisher "actualization-service-refactor/internal/adapters/rabbitmq/deletion_publisher.go"
	linkpublisher "actualization-service-refactor/internal/adapters/rabbitmq/link_publisher"
	searchpublisher "actualization-service-refactor/internal/adapters/rabbitmq/search_publisher"
	tasktotalpublisher "actualization-service-refactor/internal/adapters/rabbitmq/task_total_publisher"
	"actualization-service-refactor/internal/adapters/rest"
	"actualization-service-refactor/internal/adapters/scheduler"
	"actualization-service-refactor/internal/adapters/storageclient"
	"actualization-service-refactor/internal/adapters/taskclient"
	"actualization-service-refactor/internal/config"
	"actualization-service-refactor/internal/service"
	"actualization-service-refactor/internal/service/outgoingport"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"actualization-service-refactor/internal/adapters/rabbitmq"
	"real-estate-system/pkg/postgres"
	"real-estate-system/pkg/rabbitmq/rabbitmq_common"
	"real-estate-system/pkg/rabbitmq/rabbitmq_producer"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type App struct {
	// config        *config.Config
	dbPool        *pgxpool.Pool
	connManager   *rabbitmq_common.ConnectionManager
	connGrpc      *grpc.ClientConn
	eventProducer *rabbitmq_producer.Publisher
	logger        outgoingport.LoggerPort

	apiServer  *rest.Server
	worker *scheduler.Worker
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

	dbPool, err := postgres.NewClient(context.Background(), postgres.Config{DatabaseURL: cfg.Database.DSN()})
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

	conn, err := grpc.NewClient(cfg.StorageSvc.DSN(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		connManager.Close()
		eventProducer.Close()
		dbPool.Close()
		appLogger.Error(context.Background(), "Failed to create grpc client", err, nil)
		return nil, fmt.Errorf("failed to connect to create grpc client: %w", err)
	}

	storageClient := storageclient.NewStorageClientAdapter(conn)
	
	pgRepo, _ := postgresadapter.NewCampaignRepository(dbPool)
	rmqLinkPublisher := linkpublisher.NewLinkPublisher(eventProducer, rabbitmq.KufarRoutingKeyLinkProcessing, rabbitmq.RealtRoutingKeyLinkProcessing)
	rmqSearchPublisher := searchpublisher.NewSearchPublisher(eventProducer, rabbitmq.KufarRoutingKeyTaskProcessing, rabbitmq.RealtRoutingKeyTaskProcessing)
	taskTotalPublisher := tasktotalpublisher.NewTaskTotalPublisherAdapter(eventProducer, rabbitmq.RoutingKeyExpectationsProcessing)
	deletionPublisher := deletionpublisher.NewDeletionPublisher(eventProducer, rabbitmq.RoutingKeyDeleteTasks)
	
	taskClient := taskclient.NewTaskClientAdapter(cfg.TaskSvc.DSN())

	//REST
	campaignSvc := service.NewCampaignService(pgRepo, taskClient, rmqLinkPublisher, rmqSearchPublisher, taskTotalPublisher, deletionPublisher, storageClient)
	campaignHandl := rest.NewCampaignHandler(campaignSvc, campaignSvc, campaignSvc, campaignSvc, campaignSvc, campaignSvc, campaignSvc, campaignSvc)
	apiServer := rest.NewServer(cfg.HttpServer.Port, campaignHandl, baseLogger)
	
	//worker
	worker := scheduler.NewWorker(campaignSvc, 30*time.Second, baseLogger)
	
	application := &App{
		// config:        cfg,
		dbPool:        dbPool,
		connManager:   connManager,
		connGrpc:      conn,
		logger:        appLogger,
		eventProducer: eventProducer,

		apiServer: apiServer,
		worker: worker,
	}

	return application, nil
}

func (a *App) Run() error {
	appCtx, cancelApp := context.WithCancel(context.Background())

	var wg sync.WaitGroup

	defer func() {
		shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancelShutdown()

		a.logger.Debug(shutdownCtx, "Shutdown sequence initiated...", nil)

		if a.apiServer != nil {
			if err := a.apiServer.Stop(context.Background()); err != nil {
				a.logger.Error(shutdownCtx, "Error during API server shutdown", err, nil)
			}
		}

		a.logger.Debug(shutdownCtx, "Waiting for background workers to finish...", nil)
		wg.Wait() // <-- Главный поток блокируется здесь, пока воркер не скажет wg.Done()
		a.logger.Debug(shutdownCtx, "Background workers finished.", nil)

		if a.eventProducer != nil {
			if err := a.eventProducer.Close(); err != nil {
				a.logger.Error(shutdownCtx, "Error closing event producer", err, nil)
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

		if a.connGrpc != nil {
			if err := a.connGrpc.Close(); err != nil {
				a.logger.Error(shutdownCtx, "Error closing grpc connection", err, nil)
			}
		}

		a.logger.Info(shutdownCtx, "Application shut down gracefully.", nil)
	}()

	a.logger.Info(appCtx, "Application is starting...", nil)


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
