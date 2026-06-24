package rest

import (
	"net/http"

	"favorites-service-refactor/internal/contextkeys"
	"favorites-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

func (h *FavoritesHandler) GetUserFavoritesIds(w http.ResponseWriter, r *http.Request) {
	logger := contextkeys.LoggerFromContext(r.Context()).WithFields(outgoingport.Fields{"handler": "GetUserFavoritesIds"})

	// Извлекаем userID из контекста, который был добавлен middleware
	userID, ok := r.Context().Value(userIDKey).(uuid.UUID)
	if !ok {
		logger.Error(r.Context(), "Invalid or missing user ID in context", nil, nil)
		WriteJSONError(w, http.StatusUnauthorized, "Invalid user ID in context")
		return
	}

	handlerLogger := logger.WithFields(outgoingport.Fields{
		"user_id": userID,
	})
	handlerLogger.Debug(r.Context(), "Processing request to get user favorites ids", nil)

	ids, err := h.getIdsSvc.GetIds(r.Context(), userID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	RespondWithJSON(w, http.StatusOK, ids)
}
