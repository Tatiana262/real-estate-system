package rest

import (
	"net/http"
	"task-service-refactor/internal/contextkeys"
	"task-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

// GET /api/v1/tasks
func (h *TaskHandler) GetUserTasks(w http.ResponseWriter, r *http.Request) {
	
	logger := contextkeys.LoggerFromContext(r.Context()).WithFields(outgoingport.Fields{
		"handler": "TaskHandler",
		"method": "GetUserTasks",
	})
	
	userID, ok := r.Context().Value(userIDKey).(uuid.UUID)
	if !ok {
		logger.Error(r.Context(), "User ID in context for SSE subscription invalid or missing", nil, nil)
		WriteJSONError(w, http.StatusUnauthorized, "User ID not found in context")
		return
	}

	// Предполагаем, что вы добавите этот метод в TaskService и Repository
	tasks, err := h.userTasksProcessor.GetUserTasks(r.Context(), userID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	var response []TaskResponse
	for _, t := range tasks {
		response = append(response, MapTaskToDTO(t))
	}
	if response == nil {
		response = []TaskResponse{}
	}

	RespondWithJSON(w, http.StatusOK, response)
}