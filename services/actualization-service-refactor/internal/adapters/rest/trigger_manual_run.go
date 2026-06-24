package rest

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// POST /api/v1/campaigns/{id}/run
func (h *CampaignHandler) TriggerManualRun(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(userIDKey).(uuid.UUID)

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		WriteJSONError(w, http.StatusBadRequest, "Invalid campaign ID format")
		return
	}


	err = h.serviceRunManual.TriggerManualRun(r.Context(), id, userID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusAccepted)
}
