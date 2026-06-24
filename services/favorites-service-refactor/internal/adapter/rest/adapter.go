package rest

import (
	"context"
	"net/http"

	"favorites-service-refactor/internal/service/outgoingport"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// Server - наш REST API сервер.
type Server struct {
	httpServer *http.Server
	logger     outgoingport.LoggerPort
}

func NewServer(port string, handlers *FavoritesHandler, baseLogger outgoingport.LoggerPort) *Server {
	r := chi.NewRouter()

	// serverLogger := baseLogger.WithFields(core_port.Fields{"component": "rest_server"})

	// Middleware
	r.Use(LoggerMiddleware(baseLogger))
	r.Use(middleware.Recoverer)
	r.Use(middleware.SetHeader("Content-Type", "application/json"))

	r.Route("/api/v1/favorites", func(r chi.Router) {
		r.Use(AuthMiddleware)

		r.Get("/", handlers.GetUserFavorites)
		r.Get("/ids", handlers.GetUserFavoritesIds)
		r.Get("/count", handlers.GetFavoritesCount)
		r.Post("/", handlers.AddToFavorites)
		r.Delete("/{masterObjectID}", handlers.RemoveFromFavorites)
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
	s.logger.Info(ctx, "Stopping REST server...", nil)
	return s.httpServer.Shutdown(ctx)
}
