package rest

import (
	"encoding/json"
	"errors"
	"net/http"

	"actualization-service-refactor/internal/adapters/incomingport"
	"actualization-service-refactor/internal/domain/errorsx"
	"actualization-service-refactor/internal/service/outgoingport"

	"github.com/go-playground/validator/v10"
)

type CampaignHandler struct {
	serviceActivate        incomingport.ActivateCampaignProcessor
	serviceCreate          incomingport.CreateCampaignProcessor
	serviceGetAll          incomingport.GetAllCampaignsProcessor
	serviceRunManual       incomingport.ManualRunProcessor
	servicePause           incomingport.PauseCampaignProcessor
	serviceUpdate          incomingport.UpdateSettingsProcessor
	serviceActualizeObject incomingport.ActualizeObjectProcessor
	serviceDeleteCampaign  incomingport.DeleteCampaignProcessor

	validator *validator.Validate
}

func NewCampaignHandler(
	serviceActivate incomingport.ActivateCampaignProcessor,
	serviceCreate incomingport.CreateCampaignProcessor,
	serviceGetAll incomingport.GetAllCampaignsProcessor,
	serviceRunManual incomingport.ManualRunProcessor,
	servicePause incomingport.PauseCampaignProcessor,
	serviceUpdate incomingport.UpdateSettingsProcessor,
	serviceActualizeObject incomingport.ActualizeObjectProcessor,
	serviceDeleteCampaign  incomingport.DeleteCampaignProcessor,
) *CampaignHandler {
	return &CampaignHandler{
		serviceActivate:        serviceActivate,
		serviceCreate:          serviceCreate,
		serviceGetAll:          serviceGetAll,
		serviceRunManual:       serviceRunManual,
		servicePause:           servicePause,
		serviceUpdate:          serviceUpdate,
		serviceActualizeObject: serviceActualizeObject,
		serviceDeleteCampaign: serviceDeleteCampaign,
		validator:              validator.New(validator.WithRequiredStructEnabled()),
	}
}

func handleServiceError(w http.ResponseWriter, err error) {
	switch {
	
	case errors.Is(err, errorsx.ErrCooldownActive):
		WriteJSONError(w, http.StatusTooManyRequests, "Wait before triggering this campaign again")

	case errors.Is(err, errorsx.ErrForbidden):
		WriteJSONError(w, http.StatusForbidden, "Permission denied")

	case errors.Is(err, errorsx.ErrDomainValidation):
		WriteJSONError(w, http.StatusUnprocessableEntity, err.Error())

	case errors.Is(err, outgoingport.ErrCampaignAlreadyExists):
		WriteJSONError(w, http.StatusConflict, "Campaign already exists")

	case errors.Is(err, outgoingport.ErrNotFound):
		WriteJSONError(w, http.StatusNotFound, "Campaign was not found")

	case errors.Is(err, outgoingport.ErrDatabaseAccess):
		WriteJSONError(w, http.StatusServiceUnavailable, "Database unavailable")

	case errors.Is(err, outgoingport.ErrStorageInfrastructureFailure):
		WriteJSONError(w, http.StatusServiceUnavailable, "Storage service unavailable")

	case errors.Is(err, outgoingport.ErrDataUnprocessable):
		WriteJSONError(w, http.StatusUnprocessableEntity, "Storage service can't process data")
	
	default:
		WriteJSONError(w, http.StatusInternalServerError, "An internal server error occurred")
	}
}

// writeJSONError отправляет JSON-ответ с полем error и заданным статусом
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
