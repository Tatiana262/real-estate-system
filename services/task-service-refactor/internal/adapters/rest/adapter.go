package rest

import (
	"context"
	"net/http"
	"task-service-refactor/internal/service/outgoingport"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
)

type Server struct {
	httpServer *http.Server
	logger     outgoingport.LoggerPort
}


func NewServer(port string, h *TaskHandler, baseLogger outgoingport.LoggerPort) *Server {
	r := chi.NewRouter()

	r.Use(LoggerMiddleware(baseLogger)) // Логирует каждый запрос (метод, путь, время выполнения)
	r.Use(middleware.Recoverer)         // Перехватывает паники и возвращает 500 ошибку, чтобы сервер не упал
	r.Use(AuthMiddleware)

	r.Route("/api/v1/tasks", func(r chi.Router) {
		r.Post("/", h.CreateTask)          // Создать задачу
		r.Get("/", h.GetUserTasks)         // Получить список задач пользователя
		r.Get("/campaign/{campaignId}", h.GetTasksByCampaign) 
		r.Get("/stream", h.StreamUpdates)  // SSE стрим!

		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", h.GetTaskStatus)    
			r.Delete("/", h.DeleteTask)
			r.Post("/fail", h.FailTask) 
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
