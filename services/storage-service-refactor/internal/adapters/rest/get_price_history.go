package rest

import (
	"net/http"
	"storage-service-refactor/internal/adapters/incomingport"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type GetPriceHistoryHandler struct {
	service incomingport.PriceHistoryProcessor
}

func NewGetPriceHistoryHandler(svc incomingport.PriceHistoryProcessor) *GetPriceHistoryHandler {
	return &GetPriceHistoryHandler{
		service: svc,
	}
}

func (h *GetPriceHistoryHandler) GetPriceHistory(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "masterID")
	masterID, err := uuid.Parse(idParam)
	if err != nil {
		WriteJSONError(w, http.StatusBadRequest, "Invalid master ID format")
		return
	}

	result, err := h.service.GetPriceHistory(r.Context(), masterID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	RespondWithJSON(w, http.StatusOK, result)
}