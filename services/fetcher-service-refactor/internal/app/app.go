package app

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"fetcher-service-refactor/internal/adapters/grpcadapter"
	"fetcher-service-refactor/internal/adapters/httpclient"
	"fetcher-service-refactor/internal/adapters/logger"
	"fetcher-service-refactor/internal/config"
	"fetcher-service-refactor/internal/domain/aggregate"
	"fetcher-service-refactor/internal/service"
	"fetcher-service-refactor/internal/service/outgoingport"
)

type App struct {
	config *config.Config
	server *grpcadapter.GrpcServer
	logger outgoingport.LoggerPort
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

	httpClient := httpclient.NewHttpClient()
	pool, err := aggregate.BuildProxyPoolFromStrings(cfg.ProxyPool.Proxies, cfg.ProxyPool.BanTimeout)
	if err != nil {
		appLogger.Error(context.Background(), "failed to create proxy pool", err, nil)
		return nil, fmt.Errorf("failed to create proxy pool: %w", err)
	}
	fetchSvc := service.NewFetchURLService(pool, httpClient, cfg.ProxyPool.Delay)
	fetchHndl := grpcadapter.NewFetcherHandler(fetchSvc)
	server, err := grpcadapter.NewGrpcServer(cfg.GrpcServer.Port, fetchHndl, baseLogger)
	if err != nil {
		appLogger.Error(context.Background(), "failed to create grpc server", err, nil)
		return nil, fmt.Errorf("failed to create grpc server: %w", err)
	}

	return &App{
		config: cfg,
		server: server,
		logger: baseLogger,
	}, nil
}

func (a *App) Run() error {
	appCtx, cancelApp := context.WithCancel(context.Background())
	defer cancelApp()

	serverErrors := make(chan error, 1)

	go func() {
		a.logger.Info(appCtx, "gRPC server is starting", outgoingport.Fields{"port": a.config.GrpcServer.Port})
		if err := a.server.Start(); err != nil {
			// Если сервер не смог запуститься - шлем ошибку в канал
			serverErrors <- err
		}
	}()

	// 2. Ожидаем сигнала
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-quit:
		a.logger.Warn(appCtx, "Received OS signal", outgoingport.Fields{"signal": sig.String()})
	case err := <-serverErrors:
		a.logger.Error(appCtx, "Server failed", err, nil)
		return err // Выходим сразу, сервер уже упал
	}

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), a.config.App.ShutdownTimeout)
	defer cancelShutdown()

	a.logger.Info(shutdownCtx, "Stopping gRPC server...", nil)
	return a.server.Stop(shutdownCtx)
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
