package rest

import (
	"net/http"
	"strconv"
	"time"

	"favorites-service-refactor/internal/contextkeys"
	"favorites-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

type ListingCard struct {
	MasterID        uuid.UUID `json:"master_id"`
	DuplicatesCount int       `json:"duplicates_count"`
	PriceUSD        float64   `json:"price_usd"`
	PriceBYN        float64   `json:"price_byn"`
	PriceType       string    `json:"price_type"`
	Images          []string  `json:"images"`
	Address         string    `json:"address"`
	Title           string    `json:"title"`
	ParsedAt        time.Time `json:"parsed_at"`

	Status string `json:"status"`
}

type ListingCardsResponse struct {
	Data  []ListingCard `json:"data"`
	Total int64         `json:"total"`
}

func (h *FavoritesHandler) GetUserFavorites(w http.ResponseWriter, r *http.Request) {
	logger := contextkeys.LoggerFromContext(r.Context()).WithFields(outgoingport.Fields{"handler": "GetUserFavorites"})

	// Извлекаем userID из контекста, который был добавлен middleware
	userID, ok := r.Context().Value(userIDKey).(uuid.UUID)
	if !ok {
		logger.Error(r.Context(), "Invalid or missing user ID in context", nil, nil)
		WriteJSONError(w, http.StatusUnauthorized, "Invalid user ID in context")
		return
	}

	// Парсим параметры пагинации
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if limit <= 0 {
		limit = 20 // Значение по умолчанию
	}
	if offset < 0 {
		offset = 0
	}

	handlerLogger := logger.WithFields(outgoingport.Fields{
		"user_id": userID,
		"limit":   limit,
		"offset":  offset,
	})
	handlerLogger.Debug(r.Context(), "Processing request to get user favorites", nil)

	// Вызываем Use Case
	paginatedResult, err := h.getObjectsSvc.GetFavorites(r.Context(), userID, limit, offset)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	// Маппим результат из домена в DTO ответа
	response := ListingCardsResponse{
		Data:  make([]ListingCard, len(paginatedResult.Objects)),
		Total: paginatedResult.TotalCount,
	}
	for i, obj := range paginatedResult.Objects {
		response.Data[i] = ListingCard{
			MasterID: obj.MasterID,
			DuplicatesCount: obj.DuplicatesCount,
			PriceUSD: obj.PriceUSD,
			PriceBYN: obj.PriceBYN,
			PriceType: obj.PriceType,
			Images: obj.Images,
			Address: obj.Address,
			Title: obj.Title,
			ParsedAt: obj.ParsedAt,
			Status: obj.Status,
		}
	}

	handlerLogger.Info(r.Context(), "Successfully retrieved user favorites", outgoingport.Fields{
		"total_found":   paginatedResult.TotalCount,
		"items_on_page": len(paginatedResult.Objects),
	})

	RespondWithJSON(w, http.StatusOK, response)
}
