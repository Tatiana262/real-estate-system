package rest

import (
	"encoding/json"
	"net/http"

	"task-service-refactor/internal/contextkeys"
	"task-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	logger := contextkeys.LoggerFromContext(r.Context()).WithFields(outgoingport.Fields{
		"handler": "TaskHandler",
		"method":  "CreateTask",
	})

	userID, ok := r.Context().Value(userIDKey).(uuid.UUID)
	if !ok {
		logger.Error(r.Context(), "User ID in context for SSE subscription invalid or missing", nil, nil)
		WriteJSONError(w, http.StatusUnauthorized, "User ID not found in context")
		return
	}

	var req CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteJSONError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.validator.Struct(req); err != nil {
		WriteJSONError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	var campID, targetID *uuid.UUID
	if req.CampaignID != nil {
		parsed, err := uuid.Parse(*req.CampaignID)
		if err == nil {
			campID = &parsed
		}
	}
	if req.TargetEntityID != nil {
		parsed, err := uuid.Parse(*req.TargetEntityID)
		if err == nil {
			targetID = &parsed
		}
	}

	taskID := uuid.New()
	err := h.createTaskProcessor.CreateTask(r.Context(), taskID, campID, targetID, req.Origin, userID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	RespondWithJSON(w, http.StatusCreated, CreateTaskResponse{
		TaskID: taskID,
	})
}
