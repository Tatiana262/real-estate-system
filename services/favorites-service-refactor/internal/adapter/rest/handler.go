package rest

import (
	"encoding/json"
	"errors"
	"net/http"

	"favorites-service-refactor/internal/adapter/incomingport"
	"favorites-service-refactor/internal/service/outgoingport"
)

type FavoritesHandler struct {
	addSvc        incomingport.AddToFavoritesProcessor
	removeSvc     incomingport.RemoveFromFavoritesProcessor
	getObjectsSvc incomingport.GetUserFavoritesProcessor
	getIdsSvc     incomingport.GetUserFavoritesIdsProcessor
	getCountSvc   incomingport.GetCountProcessor
}

func NewFavoritesHandler(
	addSvc incomingport.AddToFavoritesProcessor,
	removeSvc incomingport.RemoveFromFavoritesProcessor,
	getObjectsSvc incomingport.GetUserFavoritesProcessor,
	getIdsSvc incomingport.GetUserFavoritesIdsProcessor,
	getCountSvc   incomingport.GetCountProcessor,
) *FavoritesHandler {
	return &FavoritesHandler{
		addSvc:        addSvc,
		removeSvc:     removeSvc,
		getObjectsSvc: getObjectsSvc,
		getIdsSvc:     getIdsSvc,
		getCountSvc:   getCountSvc,
	}
}

func handleServiceError(w http.ResponseWriter, err error) {
	switch {

	case errors.Is(err, outgoingport.ErrFavoritesRecordAlreadyExists):
		WriteJSONError(w, http.StatusConflict, "This item is already in your favorites")

	case errors.Is(err, outgoingport.ErrDataUnprocessable):
		WriteJSONError(w, http.StatusUnprocessableEntity, "Provided data is invalid and cannot be processed")


	case errors.Is(err, outgoingport.ErrStorageInfrastructureFailure):
		WriteJSONError(w, http.StatusServiceUnavailable, "External storage service is currently unavailable")

	case errors.Is(err, outgoingport.ErrDatabaseAccess):
		WriteJSONError(w, http.StatusInternalServerError, "An internal server error occurred")

	default:
		WriteJSONError(w, http.StatusInternalServerError, "An unexpected error occurred")
	}
}

// writeJSONError отправляет JSON-ответ с полем "error" и заданным статусом
func WriteJSONError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)

	// формируем объект ошибки
	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}

// RespondWithJSON отправляет JSON-ответ
func RespondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		http.Error(w, "Failed to marshal JSON response", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}
