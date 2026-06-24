package rest

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (h *TaskHandler) GetTaskStatus(w http.ResponseWriter, r *http.Request) {
	taskIDStr := chi.URLParam(r, "id")
	taskID, err := uuid.Parse(taskIDStr)
	if err != nil {
		WriteJSONError(w,  http.StatusBadRequest, "Invalid task ID format")
		return
	}

	task, err := h.taskStatusProcessor.GetTaskStatus(r.Context(), taskID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	RespondWithJSON(w, http.StatusOK, MapTaskToDTO(task))
}
