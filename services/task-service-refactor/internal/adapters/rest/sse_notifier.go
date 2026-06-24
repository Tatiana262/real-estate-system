package rest

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"task-service-refactor/internal/domain/aggregate"
	"task-service-refactor/internal/service/outgoingport"
)

type clientChannel chan []byte

type SSENotifier struct {
	clients map[string][]clientChannel
	mu      sync.RWMutex

	// Теперь мы передаем прямо агрегат
	eventChan chan *aggregate.Task
	logger    outgoingport.LoggerPort
}


// NewSSENotifier создает и запускает новый нотификатор
func NewSSENotifier(baseLogger outgoingport.LoggerPort) *SSENotifier {

	notifierLogger := baseLogger.WithFields(outgoingport.Fields{"component": "SSENotifier"})

	notifier := &SSENotifier{
		clients:   make(map[string][]clientChannel),
		eventChan: make(chan *aggregate.Task, 100), // Буферизованный канал
		logger:    notifierLogger,
	}

	// Запускаем основную горутину-диспетчер, которая будет слушать события и рассылать их
	go notifier.dispatcher()

	return notifier
}

func (n *SSENotifier) dispatcher() {
	for task := range n.eventChan {
		// 1. Мапим агрегат в DTO (то, что пойдет на фронт)
		// Используем ту же логику маппинга, что и в REST хендлере
		dto := MapTaskToDTO(task)

		eventBytes, _ := json.Marshal(dto)

		// 2. Форматируем сообщение.
		// Тип события можно выводить из статуса: task.updated, task.completed
		eventType := "task.updated"
		if task.Status().IsFinished() {
			eventType = "task.finished"
		}

		sseMessage := []byte(fmt.Sprintf("event: %s\ndata: %s\n\n", eventType, string(eventBytes)))

		// 3. Рассылка
		userID := task.UserID().String() // Теперь это поле есть в агрегате

		n.mu.RLock()
		if channels, found := n.clients[userID]; found {
			for _, ch := range channels {
				select {
				case ch <- sseMessage:
				default:
					// Канал переполнен, пропускаем
				}
			}
		}
		n.mu.RUnlock()
	}
}

// NotifyTaskUpdated реализует интерфейс порта
func (n *SSENotifier) NotifyTaskUpdated(ctx context.Context, task *aggregate.Task) {
	// Просто кидаем в канал, диспетчер сделает остальное
	n.eventChan <- task
}


func (n *SSENotifier) AddClient(ctx context.Context, userID string) clientChannel {
	n.mu.Lock()
	defer n.mu.Unlock()

	ch := make(clientChannel, 100) // Канал для одного клиента
	n.clients[userID] = append(n.clients[userID], ch)

	n.logger.Info(ctx, "Client connected for user", outgoingport.Fields{
		"user_id":         userID,
		"total_connections_for_user": len(n.clients[userID]),
	})
	
	return ch
}

// RemoveClient удаляет канал клиента при отключении
// Этот метод будет вызывается из HTTP-хендлера, когда клиент закрывает соединение
func (n *SSENotifier) RemoveClient(ctx context.Context, userID string, ch clientChannel) {
	n.mu.Lock()
	defer n.mu.Unlock()

	if channels, found := n.clients[userID]; found {
		newChannels := make([]clientChannel, 0)
		for _, c := range channels {
			// Сравниваем указатели на каналы, чтобы найти и удалить нужный
			if c != ch {
				newChannels = append(newChannels, c)
			}
		}

		if len(newChannels) == 0 {
			delete(n.clients, userID)
			n.logger.Debug(ctx, "Last client disconnected for user. User removed.", outgoingport.Fields{"user_id": userID})
		} else {
			n.clients[userID] = newChannels
			n.logger.Info(ctx, "Client disconnected for user.", outgoingport.Fields{
				"user_id":             userID,
				"remaining_connections": len(newChannels),
			})
		}
	}
}