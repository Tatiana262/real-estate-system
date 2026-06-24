package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"real-estate-system/pkg/postgres"
	"strings"
	"syscall"

	"favorites-service-refactor/internal/adapter/logger"
	postgresadapter "favorites-service-refactor/internal/adapter/postgres"
	"favorites-service-refactor/internal/adapter/rest"
	"favorites-service-refactor/internal/adapter/storageclient"
	"favorites-service-refactor/internal/config"
	"favorites-service-refactor/internal/service"
	"favorites-service-refactor/internal/service/outgoingport"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type App struct {
	dbPool *pgxpool.Pool
	logger outgoingport.LoggerPort

	apiServer *rest.Server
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

	dbPool, err := postgres.NewClient(context.Background(), postgres.Config{DatabaseURL: cfg.Database.DSN()})
	if err != nil {
		appLogger.Error(context.Background(), "Failed to connect to PostgreSQL", err, nil)
		return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}
	appLogger.Debug(context.Background(), "Successfully connected to PostgreSQL pool!", nil)

	pgRepo, _ := postgresadapter.NewPostgresFavoritesRepository(dbPool)

	conn, err := grpc.NewClient(cfg.StorageSvc.DSN(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		dbPool.Close()
		appLogger.Error(context.Background(), "Failed to create grpc client", err, nil)
		return nil, fmt.Errorf("failed to connect to create grpc client: %w", err)
	}
	storageClient := storageclient.NewStorageClientAdapter(conn)

	addSvc := service.NewAddToFavoritesService(pgRepo)
	removeSvc := service.NewRemoveFromFavoritesService(pgRepo)
	getFavoritesSvc := service.NewGetUserFavoritesService(pgRepo, storageClient)
	getIdsSvc := service.NewGetUserFavoritesIdsService(pgRepo)
	getCountSvc := service.NewGetFavoritesCountService(pgRepo)

	handl := rest.NewFavoritesHandler(addSvc, removeSvc, getFavoritesSvc, getIdsSvc, getCountSvc)
	apiServer := rest.NewServer(cfg.HttpServer.Port, handl, baseLogger)

	return &App{
		dbPool:    dbPool,
		logger:    appLogger,
		apiServer: apiServer,
	}, nil
}

func (a *App) Run() error {
	// Создаем единый контекст для всего приложения для управления graceful shutdown
	appCtx, cancelApp := context.WithCancel(context.Background())
	// defer cancelApp()

	defer func() {
		ctx := context.Background()
		a.logger.Debug(ctx, "Shutdown sequence initiated...", nil)

		if a.apiServer != nil {
			if err := a.apiServer.Stop(context.Background()); err != nil {
				a.logger.Error(ctx, "Error during API server shutdown", err, nil)
			}
		}

		if a.dbPool != nil {
			a.dbPool.Close()
			a.logger.Debug(ctx, "PostgreSQL pool closed.", nil)
		}

		a.logger.Info(ctx, "Application shut down gracefully.", nil)
	}()

	a.logger.Info(appCtx, "Application is starting...", nil)

	serverErrors := make(chan error, 1)
	go func() {
		if err := a.apiServer.Start(appCtx); err != nil && err != http.ErrServerClosed {
			serverErrors <- err
		}
	}()

	// Ожидание сигнала на завершение или ошибки от одного из компонентов
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	a.logger.Debug(appCtx, "Application running. Waiting for signals or server error...", nil)
	select {
	case receivedSignal := <-quit:
		a.logger.Warn(appCtx, "Received OS signal, shutting down...", outgoingport.Fields{"signal": receivedSignal.String()})
	case <-appCtx.Done():
		a.logger.Warn(appCtx, "Context was cancelled unexpectedly, shutting down...", nil)
	case err := <-serverErrors:
		a.logger.Error(appCtx, "Server failed to start, shutting down", err, nil)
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
