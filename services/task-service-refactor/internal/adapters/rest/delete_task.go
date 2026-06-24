package rest

import (
	"net/http"
	"task-service-refactor/internal/contextkeys"
	"task-service-refactor/internal/service/outgoingport"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	logger := contextkeys.LoggerFromContext(r.Context()).WithFields(outgoingport.Fields{
		"handler": "TaskHandler",
		"method": "DeleteTask",
	})
	
	userID, ok := r.Context().Value(userIDKey).(uuid.UUID)
	if !ok {
		logger.Error(r.Context(), "User ID in context for SSE subscription invalid or missing", nil, nil)
		WriteJSONError(w, http.StatusUnauthorized, "User ID not found in context")
		return
	}

	taskIDStr := chi.URLParam(r, "id")
	taskID, err := uuid.Parse(taskIDStr)
	if err != nil {
		WriteJSONError(w, http.StatusBadRequest, "Invalid task ID format")
		return
	}

	err = h.deleteTaskProcessor.DeleteTaskById(r.Context(), taskID, userID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent) 
}