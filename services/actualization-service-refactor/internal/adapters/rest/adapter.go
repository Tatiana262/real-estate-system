package rest

import (
	"context"
	"net/http"

	"actualization-service-refactor/internal/service/outgoingport"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/middleware"
)

type Server struct {
	httpServer *http.Server
	logger     outgoingport.LoggerPort
}

func NewServer(port string, h *CampaignHandler, baseLogger outgoingport.LoggerPort) *Server {
	r := chi.NewRouter()

	r.Use(LoggerMiddleware(baseLogger)) // Логирует каждый запрос (метод, путь, время выполнения)
	r.Use(middleware.Recoverer)         // Перехватывает паники и возвращает 500 ошибку, чтобы сервер не упал
	r.Use(AuthMiddleware)

	r.Post("/api/v1/actualize/{objectID}", h.ActualizeObject)

	r.Route("/api/v1/campaigns", func(r chi.Router) {
		
		r.Get("/", h.GetAllCampaigns)
		r.Post("/", h.CreateCampaign)

		// Действия с конкретной кампанией
		r.Route("/{id}", func(r chi.Router) {
			r.Post("/run", h.TriggerManualRun)
			r.Post("/pause", h.PauseCampaign)
			r.Post("/activate", h.ActivateCampaign)
			r.Patch("/settings", h.UpdateSettings)
			r.Delete("/", h.DeleteCampaign)
		})
	})

	return &Server{
		httpServer: &http.Server{
			Addr:    ":" + port,
			Handler: r,
		},
		logger: baseLogger,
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
