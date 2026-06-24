package rest

import (
	"encoding/json"
	"errors"
	"net/http"

	"task-service-refactor/internal/adapters/incomingport"
	"task-service-refactor/internal/domain/errorsx"
	"task-service-refactor/internal/service/outgoingport"

	"github.com/go-playground/validator/v10"
)

type TaskHandler struct {
	userTasksProcessor     incomingport.GetUserTasksProcessor
	taskStatusProcessor    incomingport.GetTaskStatusProcessor
	campaignTasksProcessor incomingport.GetCampaignTasksProcessor
	failTaskProcessor      incomingport.FailTaskProcessor
	createTaskProcessor    incomingport.CreateTaskProcessor
	staleTaskProcessor     incomingport.StaleTasksProcessor
	deleteTaskProcessor    incomingport.DeleteTaskByIdProcessor

	sseNotifier *SSENotifier

	validator *validator.Validate
}

func NewTaskHandler(
	userTasksProcessor incomingport.GetUserTasksProcessor,
	taskStatusProcessor incomingport.GetTaskStatusProcessor,
	campaignTasksProcessor incomingport.GetCampaignTasksProcessor,
	failTaskProcessor incomingport.FailTaskProcessor,
	createTaskProcessor incomingport.CreateTaskProcessor,
	staleTaskProcessor incomingport.StaleTasksProcessor,
	deleteTaskProcessor incomingport.DeleteTaskByIdProcessor,
	sse *SSENotifier,
) *TaskHandler {
	return &TaskHandler{
		userTasksProcessor:     userTasksProcessor,
		taskStatusProcessor:    taskStatusProcessor,
		campaignTasksProcessor: campaignTasksProcessor,
		failTaskProcessor:      failTaskProcessor,
		createTaskProcessor:    createTaskProcessor,
		staleTaskProcessor:     staleTaskProcessor,
		deleteTaskProcessor:    deleteTaskProcessor,
		sseNotifier:            sse,
		validator:              validator.New(validator.WithRequiredStructEnabled()),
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

func handleServiceError(w http.ResponseWriter, err error) {
	switch {

	case errors.Is(err, errorsx.ErrInvalidStatusTransition):
		WriteJSONError(w, http.StatusConflict, "Invalid status transition")

	case errors.Is(err, errorsx.ErrTaskAlreadyFinished):
		WriteJSONError(w, http.StatusConflict, "Task already finished")

	case errors.Is(err, errorsx.ErrCannotDeleteRunningTask):
		WriteJSONError(w, http.StatusConflict, "Running task deletion failed")

	case errors.Is(err, errorsx.ErrForbidden):
		WriteJSONError(w, http.StatusForbidden, "Forbidden operation for this user")

	case errors.Is(err, outgoingport.ErrNotFound):
		WriteJSONError(w, http.StatusNotFound, "Task was not found")

	case errors.Is(err, outgoingport.ErrDatabaseAccess):
		WriteJSONError(w, http.StatusServiceUnavailable, "Database unavailable")

	case errors.Is(err, outgoingport.ErrDataUnprocessable):
		WriteJSONError(w, http.StatusUnprocessableEntity, "Unprocessable data")

	case errors.Is(err, errorsx.ErrDomainValidation) || errors.Is(err, errorsx.ErrDomainLogic) :
		WriteJSONError(w, http.StatusUnprocessableEntity, err.Error())


	default:
		WriteJSONError(w, http.StatusInternalServerError, "An internal server error occurred")
	}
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
