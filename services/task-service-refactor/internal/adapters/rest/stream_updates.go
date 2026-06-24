package rest

import (
	"fmt"
	"net/http"
	"task-service-refactor/internal/contextkeys"
	"task-service-refactor/internal/service/outgoingport"
	"time"

	"github.com/google/uuid"
)

// GET /api/v1/tasks/stream
func (h *TaskHandler) StreamUpdates(w http.ResponseWriter, r *http.Request) {
	logger := contextkeys.LoggerFromContext(r.Context()).WithFields(outgoingport.Fields{
		"handler": "TaskHandler",
		"method": "StreamUpdates",
	})

	userID, ok := r.Context().Value(userIDKey).(uuid.UUID)
	if !ok {
		logger.Error(r.Context(), "User ID in context for SSE subscription invalid or missing", nil, nil)
		WriteJSONError(w, http.StatusUnauthorized, "User ID not found in context")
		return
	}

	handlerLogger := logger.WithFields(outgoingport.Fields{
		"user_id": userID,
	})
	handlerLogger.Info(r.Context(), "New client subscribing to SSE events", nil)

	// 1. Проверяем, поддерживает ли клиент SSE
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	
	ch := h.sseNotifier.AddClient(r.Context(), userID.String())
	defer h.sseNotifier.RemoveClient(r.Context(), userID.String(), ch)

	// 4. Сигнал о подключении (чтобы фронт снял лоадер)
	fmt.Fprintf(w, "event: connected\ndata: {}\n\n")
	flusher.Flush()

	// 5. Тот самый Keep-Alive тикер!
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	// 4. Бесконечный цикл чтения из канала
	for {
		select {
		case <-r.Context().Done():
			handlerLogger.Debug(r.Context(), "SSE client disconnected.", nil)
			return
			
		case msg := <-ch:
			// Диспетчер прислал нам готовое SSE-сообщение (с префиксами "event:" и "data:")
			_, err := w.Write(msg)
			if err != nil {
				handlerLogger.Error(r.Context(), "Error writing to client, closing SSE connection", err, nil)
				return 
			}
			flusher.Flush() // Проталкиваем буфер в сеть!

		case <-ticker.C:
			// Отправляем комментарий-пинг
			if _, err := fmt.Fprintf(w, ": keep-alive\n\n"); err != nil {
				return // Ошибка записи в сокет
			}
			flusher.Flush()
		
		}
	}
}