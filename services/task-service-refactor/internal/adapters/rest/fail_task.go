package rest

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// POST /api/v1/tasks/{id}/fail
func (h *TaskHandler) FailTask(w http.ResponseWriter, r *http.Request) {
	// 1. Парсим ID задачи
	taskIDStr := chi.URLParam(r, "id")
	taskID, err := uuid.Parse(taskIDStr)
	if err != nil {
		WriteJSONError(w,  http.StatusBadRequest, "Invalid task ID format")
		return
	}


	// 3. Вызываем метод сервиса
	err = h.failTaskProcessor.FailTask(r.Context(), taskID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusOK)
}
