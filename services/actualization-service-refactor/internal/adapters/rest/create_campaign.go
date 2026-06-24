package rest

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

type CreateCampaignRequest struct {
	Source          string `json:"source" validate:"required"`
	Category        string `json:"category" validate:"required"`
	Location        string `json:"location" validate:"required"`
	Strategy        string `json:"strategy" validate:"required,oneof=SEARCH_NEW ACTUALIZE_ONE ACTUALIZE_ACTIVE ACTUALIZE_ARCHIVED"`
	IntervalMinutes int    `json:"interval_minutes" validate:"required,min=5"`
	BatchSize       int    `json:"batch_size" validate:"omitempty,min=1"`
}

type CreateCampaignResponse struct {
	Id string
}

// POST /api/v1/campaigns
func (h *CampaignHandler) CreateCampaign(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(userIDKey).(uuid.UUID)

	var req CreateCampaignRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteJSONError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.validator.Struct(req); err != nil {
		WriteJSONError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	id, err := h.serviceCreate.CreateCampaign(
		r.Context(),
		req.Source, req.Category, req.Location,
		req.Strategy, req.IntervalMinutes, req.BatchSize,
		userID, 
	)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	RespondWithJSON(w, http.StatusCreated, CreateCampaignResponse{Id: id.String()})
}
