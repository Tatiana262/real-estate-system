package rest

import (
	"encoding/json"
	"net/http"

	"favorites-service-refactor/internal/contextkeys"
	"favorites-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

type AddFavoriteRequest struct {
	MasterObjectID string `json:"master_object_id"`
}

func (h *FavoritesHandler) AddToFavorites(w http.ResponseWriter, r *http.Request) {
	logger := contextkeys.LoggerFromContext(r.Context()).WithFields(outgoingport.Fields{"handler": "AddToFavorites"})

	userID, ok := r.Context().Value(userIDKey).(uuid.UUID)
	if !ok {
		logger.Error(r.Context(), "Invalid or missing user ID in context", nil, nil)
		WriteJSONError(w, http.StatusUnauthorized, "Invalid user ID in context")
		return
	}

	var reqDTO AddFavoriteRequest
	if err := json.NewDecoder(r.Body).Decode(&reqDTO); err != nil {
		logger.Warn(r.Context(), "Failed to decode request body for add favorite", outgoingport.Fields{"error": err.Error()})
		WriteJSONError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	masterObjectID, err := uuid.Parse(reqDTO.MasterObjectID)
	if err != nil {
		logger.Warn(r.Context(), "Invalid master_object_id format in request", outgoingport.Fields{"provided_id": reqDTO.MasterObjectID})
		WriteJSONError(w, http.StatusBadRequest, "Invalid master_object_id format")
		return
	}

	handlerLogger := logger.WithFields(outgoingport.Fields{
		"user_id":          userID,
		"master_object_id": masterObjectID,
	})
	handlerLogger.Debug(r.Context(), "Processing request to add to favorites", nil)

	if err := h.addSvc.Add(r.Context(), userID, masterObjectID); err != nil {
		handleServiceError(w, err)
		return
	}

	handlerLogger.Info(r.Context(), "Successfully added object to favorites", nil)
	w.WriteHeader(http.StatusCreated)
}
