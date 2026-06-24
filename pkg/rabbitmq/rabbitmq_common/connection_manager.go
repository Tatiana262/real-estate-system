package rabbitmq_common

import (
	"context"
	"fmt"
	"sync"
	"time"

	"real-estate-system/pkg/common"

	amqp "github.com/rabbitmq/amqp091-go"
)

// ConnectionManager управляет единственным соединением RabbitMQ
type ConnectionManager struct {
	url        string
	connection *amqp.Connection
	mutex      sync.RWMutex
	Logger     common.Logger
}

var (
	managerInstance *ConnectionManager
	once            sync.Once
)

// GetManager создает или возвращает глобальный экземпляр менеджера (Синглтон)
func GetManager(url string, logger common.Logger) (*ConnectionManager, error) {
	var initErr error

	once.Do(func() {
		if logger == nil {
			logger = common.NewNoopLogger()
		}
		
		// Инициализируем инстанс (но соединение еще nil)
		managerInstance = &ConnectionManager{
			url:    url,
			Logger: logger,
		}

		ctx := context.Background()
		
		// Пытаемся установить ПЕРВОЕ соединение с ретраями
		// Используем наш существующий метод getConnection!
		maxAttempts := 5
		for i := 1; i <= maxAttempts; i++ {
			logger.Info(ctx, fmt.Sprintf("ConnectionManager: Initial connection attempt %d/%d...", i, maxAttempts))
			
			_, err := managerInstance.getConnection()
			if err == nil {
				break
			}

			if i == maxAttempts {
				initErr = fmt.Errorf("failed to connect to RabbitMQ after %d attempts: %w", maxAttempts, err)
				return
			}

			time.Sleep(2 * time.Second)
		}

		// Если мы здесь — соединение успешно установлено. 
		// Запускаем фоновый монитор.
		go managerInstance.handleReconnect()
	})

	if initErr != nil {
		return nil, initErr
	}

	return managerInstance, nil
}

// getConnection возвращает существующее соединение или пытается его установить
func (m *ConnectionManager) getConnection() (*amqp.Connection, error) {
	ctx := context.Background()
	m.mutex.RLock()
	if m.connection != nil && !m.connection.IsClosed() {
		m.mutex.RUnlock()
		return m.connection, nil
	}
	m.mutex.RUnlock()

	m.mutex.Lock()
	defer m.mutex.Unlock()

	// Повторная проверка, вдруг другой поток уже успел переподключиться
	if m.connection != nil && !m.connection.IsClosed() {
		return m.connection, nil
	}

	m.Logger.Debug(ctx, "ConnectionManager: Connecting...")
	conn, err := amqp.Dial(m.url)
	if err != nil {
		return nil, fmt.Errorf("ConnectionManager: failed to dial RabbitMQ: %w", err)
	}
	m.connection = conn
	m.Logger.Debug(ctx, "ConnectionManager: Connected successfully!")
	return m.connection, nil
}

// GetChannel - основной метод для получения нового канала из общего соединения
func (m *ConnectionManager) GetChannel() (*amqp.Connection, *amqp.Channel, error) {
	conn, err := m.getConnection()
	if err != nil {
		return nil, nil, err
	}
	ch, err := conn.Channel()
	if err != nil {
		return conn, nil, fmt.Errorf("ConnectionManager: failed to open a channel: %w", err)
	}
	return conn, ch, nil
}

func (m *ConnectionManager) handleReconnect() {
	ctx := context.Background()
	for {
		// Ждем секунд перед проверкой
		time.Sleep(10 * time.Second)

		m.mutex.RLock()
		// Если соединения нет или оно не закрыто, ничего не делаем
		if m.connection == nil || !m.connection.IsClosed() {
			m.mutex.RUnlock()
			continue
		}
		m.mutex.RUnlock()

		m.Logger.Debug(ctx, "ConnectionManager: Detected closed connection. Attempting to reconnect...")
		// Пытаемся переподключиться
		if _, err := m.getConnection(); err != nil {
			m.Logger.Error(ctx, err, "ConnectionManager: Reconnect failed")
		}
	}
}

// Close закрывает общее соединение RabbitMQ
func (m *ConnectionManager) Close() error {
	ctx := context.Background()
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if m.connection != nil && !m.connection.IsClosed() {
		m.Logger.Debug(ctx, "ConnectionManager: Closing the connection...")
		err := m.connection.Close()
		if err != nil {
			m.Logger.Error(ctx, err, "ConnectionManager: Failed to close connection properly")
			return err
		}
		m.Logger.Debug(ctx, "ConnectionManager: Connection closed successfully.")
		return nil
	}

	m.Logger.Debug(ctx, "ConnectionManager: Connection was already closed or not established.")
	return nil
}
