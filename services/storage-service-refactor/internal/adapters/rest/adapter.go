package rest

import (
	"context"
	"errors"
	"net/http"

	"storage-service-refactor/internal/domain/errorsx"
	"storage-service-refactor/internal/service/outgoingport"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
)

type Server struct {
	httpServer *http.Server
	logger     outgoingport.LoggerPort
}

// порты сервисов передать
func NewServer(port string, logger outgoingport.LoggerPort,
	searchHandl *SearchListingsHandler,
	listingHandl *GetListingsDetailsHandler,
	priceHandl *GetPriceHistoryHandler,
	dictsHandl *GetDictsHandler,
	favoritesHandl *GetListingsByMasterIdsHandler,
) *Server {
	r := chi.NewRouter()

	r.Use(LoggerMiddleware(logger), middleware.Recoverer)

	r.Route("/api/v1", func(r chi.Router) {

		r.Route("/dicts", func(r chi.Router) {
			r.Get("/common", dictsHandl.GetCommonDictionaries)
			r.Get("/category/{category}", dictsHandl.GetCategoryDictionaries)
			r.Get("/locations", dictsHandl.GetLocationDictionaries)
		})

		r.Route("/listings", func(r chi.Router) {
			// r.Post("/by-ids", favoritesHandl.GetListingsByMasterIds)
			r.Post("/", searchHandl.SearchListings) // Поиск
			r.Post("/count", searchHandl.GetCount)  // Быстрый счетчик

			r.Route("/{masterID}", func(r chi.Router) {
				r.Get("/", listingHandl.GetListingDetails)    // Деталка
				r.Get("/history", priceHandl.GetPriceHistory) // График цен
			})
		})
	})

	return &Server{
		httpServer: &http.Server{
			Addr:    ":" + port,
			Handler: r,
		},
		logger: logger,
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

func handleServiceError(w http.ResponseWriter, err error) {
	switch {
	
	case errors.Is(err, errorsx.ErrDomainValidation) || errors.Is(err, errorsx.ErrFiltersValidation):
		WriteJSONError(w, http.StatusBadRequest, err.Error())

	case errors.Is(err, outgoingport.ErrListingNotFound):
		WriteJSONError(w, http.StatusNotFound, "Listing not found")

	case errors.Is(err, outgoingport.ErrDatabaseAccess):
		WriteJSONError(w, http.StatusServiceUnavailable, "Database unavailable")

	case errors.Is(err, outgoingport.ErrQueuePublishFailure):
		WriteJSONError(w, http.StatusServiceUnavailable, "Message broker unavailable")

	case errors.Is(err, outgoingport.ErrDataUnprocessable):
		WriteJSONError(w, http.StatusServiceUnavailable, "Stored data is corrupted or unprocessable")

	default:
		WriteJSONError(w, http.StatusInternalServerError, "An internal server error occurred")
	}
}
