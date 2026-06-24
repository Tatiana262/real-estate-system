package app

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"real-estate-system/pkg/postgres"
	"strings"
	"syscall"
	"time"

	// "log"

	tokenadapter "authentication-service/internal/adapter/jwt"
	"authentication-service/internal/adapter/logger"
	postgresadapter "authentication-service/internal/adapter/postgres"
	redisadapter "authentication-service/internal/adapter/redis"
	"authentication-service/internal/adapter/rest"
	"authentication-service/internal/config"
	"authentication-service/internal/service"
	"authentication-service/internal/service/outgoingport"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

// App – структура приложения
type App struct {
	dbPool      *pgxpool.Pool
	redisClient *redis.Client
	apiServer   *rest.Server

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

	// 1. Инициализация низкоуровневых зависимостей
	dbPool, err := postgres.NewClient(context.Background(), postgres.Config{DatabaseURL: cfg.Database.DSN()})
	if err != nil {
		appLogger.Error(context.Background(), "Failed to connect to PostgreSQL", err, nil)
		return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}
	appLogger.Debug(context.Background(), "Successfully connected to PostgreSQL pool!", nil)

	redisClient := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.DSN(),
		Password: cfg.Redis.Password,
		DB:       0,
	})

	ctxTest, cancelTest := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelTest()
	if err := redisClient.Ping(ctxTest).Err(); err != nil {
		appLogger.Error(context.Background(), "Failed to connect to Redis", err, nil)
		dbPool.Close()
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}
	appLogger.Debug(context.Background(), "Successfully connected to Redis!", nil)

	pgRepo, _ := postgresadapter.NewUserRepository(dbPool)
	tokenRepo := redisadapter.NewRedisTokenRepository(redisClient) 

	tokenAdapter, err := tokenadapter.NewTokenService(cfg.Jwt.SecretKey)
	if err != nil {
		appLogger.Error(context.Background(), "Failed to create token service", err, nil)
		dbPool.Close()
		redisClient.Close()
		return nil, fmt.Errorf("failed to create token adapter: %w", err)
	}

	registerSvc := service.NewRegisterUserService(pgRepo, tokenRepo, tokenAdapter, cfg.Jwt.AccessTokenTTL, cfg.Jwt.RefreshTokenTTL)
	loginSvc := service.NewLoginUserService(pgRepo, tokenRepo, tokenAdapter, cfg.Jwt.AccessTokenTTL, cfg.Jwt.RefreshTokenTTL)
	validateSvc := service.NewValidateTokenService(tokenAdapter, tokenRepo)
	refreshSvc := service.NewRefreshSessionService(pgRepo, tokenRepo, tokenAdapter, cfg.Jwt.AccessTokenTTL, cfg.Jwt.RefreshTokenTTL)
	logoutSvc := service.NewLogoutService(tokenRepo, tokenAdapter)

	// REST API Server
	apiHandlers := rest.NewAuthHandlers(registerSvc, loginSvc, validateSvc, refreshSvc, logoutSvc)
	apiServer := rest.NewServer(cfg.HttpServer.Port, apiHandlers, baseLogger)

	// 5. Собираем приложение
	application := &App{
		dbPool:    dbPool,
		redisClient: redisClient, 
		apiServer: apiServer,
		logger: appLogger,
	}

	return application, nil
}

// Run запускает все компоненты приложения и управляет их жизненным циклом.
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

		if a.redisClient != nil {
			if err := a.redisClient.Close(); err != nil {
				a.logger.Error(ctx, "Error during Redis client shutdown", err, nil)
			} else {
				a.logger.Debug(ctx, "Redis connection closed.", nil)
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
