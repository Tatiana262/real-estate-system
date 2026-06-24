package rest

import (
	"context"
	"net/http"
	"time"

	"api-gateway/internal/auth"
	"api-gateway/internal/config"
	"api-gateway/internal/outgoingport"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

const internalApiPrefix = "/api/v1"

type Server struct {
	httpServer *http.Server
	logger     outgoingport.LoggerPort
}

func NewServer(cfg *config.Config, authClient *auth.Client, baseLogger outgoingport.LoggerPort) *Server {
	r := chi.NewRouter()

	r.Use(middleware.RealIP, LoggerMiddleware(baseLogger), middleware.Recoverer)
	// r.Use(middleware.Timeout(60 * time.Second))

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173"},                            // список доменов, с которых разрешены запросы
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}, // список разрешенных HTTP-методов
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},          // список разрешенных заголовков в запросе
		AllowCredentials: true,                                                         // разрешает отправку cookies и Authorization хедера
		MaxAge:           300,                                                          // на сколько секунд браузер может кэшировать результат preflight-запроса
	}))

	authMiddleware := NewAuthMiddleware(authClient)

	r.Group(func(r chi.Router) {
		r.Use(authMiddleware.Authenticate)
		
		r.Mount("/tasks/stream", CreateSSEProxy(cfg.TaskSvc.DSN(), internalApiPrefix))
	})

	r.Group(func(r chi.Router){
		r.Use(middleware.Timeout(30 * time.Second)) 


		r.Mount("/auth", CreateProxy(cfg.AuthSvc.DSN(), internalApiPrefix)) // internalApiPrefix+"/auth"

		r.Mount("/dicts", CreateProxy(cfg.StorageSvc.DSN(), internalApiPrefix))
		r.Mount("/listings", CreateProxy(cfg.StorageSvc.DSN(), internalApiPrefix))


		// Приватные маршруты (для всех авторизованных)
		r.Group(func(r chi.Router) {
			r.Use(authMiddleware.Authenticate)

			r.Mount("/favorites", CreateProxy(cfg.FavoritesSvc.DSN(), internalApiPrefix))

			r.Mount("/actualize", CreateProxy(cfg.ActualizationSvc.DSN(), internalApiPrefix))
			// r.Mount("/tasks/stream", CreateSSEProxy(cfg.TaskSvc.DSN(), internalApiPrefix))
			r.Mount("/tasks/{id}", CreateProxy(cfg.TaskSvc.DSN(), internalApiPrefix))
		})

		// Приватные маршруты (только для админов)
		r.Group(func(r chi.Router) {
			r.Use(authMiddleware.Authenticate)
			r.Use(authMiddleware.RequireRole("admin"))

			// после более специфичных
			r.Mount("/campaigns", CreateProxy(cfg.ActualizationSvc.DSN(), internalApiPrefix))

			r.Mount("/tasks", CreateProxy(cfg.TaskSvc.DSN(), internalApiPrefix))
		})

	})
	

	srv := &http.Server{
		Addr:        ":" + cfg.HttpServer.Port,
		Handler:     r,
		ReadTimeout: 15 * time.Second,  // Сколько времени дается клиенту на отправку всего запроса
		IdleTimeout: 120 * time.Second, // время отдыха сокета между завершенными HTTP-запросами.
	}

	return &Server{
		httpServer: srv,
		logger:     baseLogger,
	}
}

func (s *Server) Start(ctx context.Context) error {
	s.logger.Info(ctx, "Starting REST server", outgoingport.Fields{"address": s.httpServer.Addr})
	return s.httpServer.ListenAndServe()
}

func (s *Server) Stop(ctx context.Context) error {
	s.logger.Info(ctx, "Stopping REST server", nil)
	return s.httpServer.Shutdown(ctx)
}
