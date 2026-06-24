package rest

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type CreateTaskRequest struct {
	CampaignID     *string `json:"campaign_id,omitempty"`      // Опционально (для плановых)
	TargetEntityID *string `json:"target_entity_id,omitempty"` // Опционально (для одиночных)
	Origin         string  `json:"origin" validate:"required,oneof=SCHEDULED ON_DEMAND"`
}

type CreateTaskResponse struct {
	TaskID uuid.UUID `json:"task_id"`
}

func (h *CampaignHandler) ActualizeObject(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(userIDKey).(uuid.UUID)

	idStr := chi.URLParam(r, "objectID")
	id, err := uuid.Parse(idStr)
	if err != nil {
		WriteJSONError(w, http.StatusBadRequest, "Invalid object ID format")
		return
	}

	taskID, err := h.serviceActualizeObject.ActualizeObject(r.Context(), userID, id)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	RespondWithJSON(w, http.StatusCreated, CreateTaskResponse{
		TaskID: *taskID,
	})
}
