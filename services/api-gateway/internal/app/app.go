package app

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"api-gateway/internal/logger"
	"api-gateway/internal/auth"
	"api-gateway/internal/config"

	"api-gateway/internal/outgoingport"

	"api-gateway/internal/rest"
)

// App - основная структура приложения
type App struct {
	httpServer *rest.Server
	logger     outgoingport.LoggerPort

	authClient *auth.Client
}

// NewApp создает и настраивает все компоненты приложения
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

	// Инициализация исходящих адаптеров (клиентов)
	authClient := auth.NewClient(cfg.AuthSvc.DSN())

	// Инициализация входящего адаптера (веб-сервера)
	// Передаем ему конфигурацию и созданного клиента
	httpServer := rest.NewServer(cfg, authClient, baseLogger)

	return &App{
		httpServer: httpServer,
		logger:     appLogger,
		authClient: authClient,
	}, nil
}

// Run запускает приложение и управляет его жизненным циклом
func (a *App) Run() error {
	appCtx, cancelApp := context.WithCancel(context.Background())

	defer func() {
		shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelShutdown()

		a.logger.Debug(shutdownCtx, "Shutdown sequence initiated", nil)

		if a.httpServer != nil {
			if err := a.httpServer.Stop(context.Background()); err != nil {
				a.logger.Error(shutdownCtx, "Error during API server shutdown", err, nil)
			}
		}

		if a.authClient != nil {
			a.authClient.Close()
		}

		a.logger.Info(shutdownCtx, "Application shut down gracefully.", nil)
	}()

	serverErrors := make(chan error, 1)
	go func() {
		if err := a.httpServer.Start(appCtx); err != nil && err != http.ErrServerClosed {
			serverErrors <- err
		}
	}()

	// Настройка Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	a.logger.Debug(appCtx, "Application running. Waiting for signals or server error...", nil)
	select {
	case receivedSignal := <-quit:
		a.logger.Warn(appCtx, "Received OS signal, shutting down", outgoingport.Fields{"signal": receivedSignal.String()})
	case <-appCtx.Done():
		a.logger.Warn(appCtx, "Context was cancelled, shutting down", nil)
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
		log.Printf("Warning: Unknown log level '%s'. Defaulting to 'info'.", levelStr)
		return slog.LevelInfo
	}
}
