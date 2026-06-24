package rest

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (h *CampaignHandler) DeleteCampaign(w http.ResponseWriter, r *http.Request) {

	userID, _ := r.Context().Value(userIDKey).(uuid.UUID)

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		WriteJSONError(w, http.StatusBadRequest, "Invalid campaign ID format")
		return
	}

	err = h.serviceDeleteCampaign.DeleteCampaign(r.Context(), id, userID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent) 
}