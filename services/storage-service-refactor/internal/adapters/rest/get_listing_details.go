package rest

import (
	"net/http"

	"storage-service-refactor/internal/adapters/incomingport"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type GetListingsDetailsHandler struct {
	service incomingport.ListingDetailsProcessor
}

func NewGetListingsDetailsHandler(svc incomingport.ListingDetailsProcessor) *GetListingsDetailsHandler {
	return &GetListingsDetailsHandler{
		service: svc,
	}
}

func (h *GetListingsDetailsHandler) GetListingDetails(w http.ResponseWriter, r *http.Request) {
	// Извлекаем ID из параметров пути chi: /listings/{masterID}
	idParam := chi.URLParam(r, "masterID")
	// fmt.Printf("DEBUG: raw param from chi: '%s'\n", idParam)
	masterID, err := uuid.Parse(idParam)
	if err != nil {
		WriteJSONError(w, http.StatusBadRequest, "Invalid master ID format")
		return
	}

	result, err := h.service.GetListingDetails(r.Context(), masterID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	RespondWithJSON(w, http.StatusOK, result)
}
