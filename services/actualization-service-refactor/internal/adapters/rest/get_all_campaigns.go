package rest

import (
	"net/http"
	"time"

	"actualization-service-refactor/internal/domain/aggregate"

	"github.com/google/uuid"
)

type CampaignResponse struct {
	ID              string     `json:"id"`
	Source          string     `json:"source"`
	Category        string     `json:"category"`
	Location        string     `json:"location"`
	Strategy        string     `json:"strategy"`
	IntervalMinutes int        `json:"interval_minutes"`
	BatchSize       int        `json:"batch_size"`
	IsActive        bool       `json:"is_active"`
	LastRunAt       *time.Time `json:"last_run_at"`
	NextRunAt       *time.Time `json:"next_run_at"`
}

// GET /api/v1/campaigns
func (h *CampaignHandler) GetAllCampaigns(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(userIDKey).(uuid.UUID)

	campaigns, err := h.serviceGetAll.GetAll(r.Context(), userID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	var response []CampaignResponse
	for _, c := range campaigns {
		response = append(response, MapCampaignToDTO(c))
	}

	if response == nil {
		response = []CampaignResponse{}
	}

	RespondWithJSON(w, http.StatusOK, response)
}


func MapCampaignToDTO(c *aggregate.Campaign) CampaignResponse {
	var lastRun *time.Time
	var nextRun *time.Time

	if !c.LastRunAt().IsZero() {
		lr := c.LastRunAt()
		lastRun = &lr

		// Фронтенду полезно знать, когда будет следующий плановый запуск
		nr := lr.Add(time.Duration(c.IntervalMinutes()) * time.Minute)
		nextRun = &nr
	}

	return CampaignResponse{
		ID:              c.ID().String(),
		Source:          c.Target().Source(),
		Category:        c.Target().Category(),
		Location:        c.Target().Location(),
		Strategy:        c.Strategy().String(),
		IntervalMinutes: c.IntervalMinutes(),
		BatchSize:       c.BatchSize(),
		IsActive:        c.IsActive(),
		LastRunAt:       lastRun,
		NextRunAt:       nextRun,
	}
}
