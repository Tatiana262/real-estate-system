package rest

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (h *TaskHandler) GetTasksByCampaign(w http.ResponseWriter, r *http.Request) {
	
	campaignIDStr := chi.URLParam(r, "campaignId")
	campaignID, err := uuid.Parse(campaignIDStr)
	if err != nil {
		WriteJSONError(w,  http.StatusBadRequest, "Invalid campaign ID format")
		return
	}

	// 3. Идем в сервис (Вам нужно добавить метод GetTasksByCampaign в TaskService!)
	tasks, err := h.campaignTasksProcessor.GetCampaignTasks(r.Context(), campaignID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	// 5. Мапим в DTO и отдаем
	var response []TaskResponse
	for _, t := range tasks {
		response = append(response, MapTaskToDTO(t))
	}
	if response == nil {
		response = []TaskResponse{}
	}

	RespondWithJSON(w, http.StatusOK, response)
}
