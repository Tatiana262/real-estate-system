package rest

import (
	"net/http"

	"favorites-service-refactor/internal/contextkeys"
	"favorites-service-refactor/internal/service/outgoingport"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (h *FavoritesHandler) RemoveFromFavorites(w http.ResponseWriter, r *http.Request) {
	logger := contextkeys.LoggerFromContext(r.Context()).WithFields(outgoingport.Fields{"handler": "RemoveFromFavorites"})

	userID, ok := r.Context().Value(userIDKey).(uuid.UUID)
	if !ok {
		logger.Error(r.Context(), "Invalid or missing user ID in context", nil, nil)
		WriteJSONError(w, http.StatusUnauthorized, "Invalid user ID in context")
		return
	}

	// Получаем ID из URL-параметра
	masterObjectIDStr := chi.URLParam(r, "masterObjectID")
	masterObjectID, err := uuid.Parse(masterObjectIDStr)
	if err != nil {
		logger.Warn(r.Context(), "Invalid masterObjectID in URL", outgoingport.Fields{"provided_id": masterObjectIDStr})
		WriteJSONError(w, http.StatusBadRequest, "Invalid masterObjectID in URL")
		return
	}

	handlerLogger := logger.WithFields(outgoingport.Fields{
		"user_id":          userID,
		"master_object_id": masterObjectID,
	})
	handlerLogger.Debug(r.Context(), "Processing request to remove from favorites", nil)

	if err := h.removeSvc.Remove(r.Context(), userID, masterObjectID); err != nil {
		handleServiceError(w, err)
		return
	}

	handlerLogger.Info(r.Context(), "Successfully removed object from favorites", nil)
	w.WriteHeader(http.StatusNoContent) 
}
