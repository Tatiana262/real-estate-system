package rest

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type UpdateSettingsRequest struct {
	IntervalMinutes int `json:"interval_minutes" validate:"omitempty,min=5"`
	BatchSize       int `json:"batch_size" validate:"omitempty,min=1"`
}

// PATCH /api/v1/campaigns/{id}/settings
func (h *CampaignHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {

	
	userID, _ := r.Context().Value(userIDKey).(uuid.UUID)

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		WriteJSONError(w, http.StatusBadRequest, "Invalid campaign ID format")
		return
	}

	var req UpdateSettingsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteJSONError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}

	if err := h.validator.Struct(req); err != nil {
		WriteJSONError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.IntervalMinutes > 0 {
		if err := h.serviceUpdate.UpdateSettings(r.Context(), id, req.IntervalMinutes, req.BatchSize, userID); err != nil {
			handleServiceError(w, err)
			return
		}
	}

	w.WriteHeader(http.StatusOK)
}
