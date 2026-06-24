package outgoingport

import "errors"

var (
	// Ошибка сети, прокси или 5xx статусы от целевого сервера
	ErrFetchInfrastructureFailure = errors.New("fetch infrastructure failure")
	// Ошибка отправки сообщения в очередь (упал RabbitMQ)
	ErrQueuePublishFailure = errors.New("queue publish failure")

	ErrDatabaseAccess = errors.New("database error")
)

var (
	// Целевой сервер доступен, но данные невозможно прочитать
	// (изменилась верстка HTML, не найден JSON, не распарсился ответ)
	ErrDataUnprocessable = errors.New("data unprocessable")

	// Целевой сервер вернул статус, говорящий о невалидности запроса (400, 403)
	ErrUnexpectedStatus = errors.New("unexpected http status")
)

var ErrRateLimit = errors.New("too many requests")
var ErrNotFound = errors.New("page not found")
