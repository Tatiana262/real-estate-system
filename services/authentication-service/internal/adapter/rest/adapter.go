package rest

import (
	"context"
	"net/http"

	"authentication-service/internal/service/outgoingport"

	// "log"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// Server - наш REST API сервер.
type Server struct {
	httpServer *http.Server
	logger     outgoingport.LoggerPort
}

// NewServer создает новый экземпляр сервера.
func NewServer(port string, handlers *AuthHandlers, baseLogger outgoingport.LoggerPort) *Server {
	r := chi.NewRouter()


	// Middleware
	r.Use(LoggerMiddleware(baseLogger))
	r.Use(middleware.Recoverer)
	r.Use(middleware.SetHeader("Content-Type", "application/json"))

	// Роуты
	r.Route("/api/v1/auth", func(r chi.Router) {
		r.Post("/register", handlers.Register)
		r.Post("/login", handlers.Login)
		r.Get("/validate", handlers.ValidateToken)

		r.Post("/refresh", handlers.Refresh)
		r.Post("/logout", handlers.Logout)
	})

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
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
