package rabbitmq

import "time"

const (
	PrefetchCountQueueExpectationsProcessing = 10
	MaxRetriesQueueExpectationsProcessing    = 3

	PrefetchCountQueueProgressProcessing = 20
	MaxRetriesQueueProgressProcessing    = 3

	PrefetchCountQueueDeletionProcessing = 5
	MaxRetriesQueueDeletionProcessing    = 3
)

const (
	BatchSizeQueueExpectationsProcessing    = 5
	BatchTimeoutQueueExpectationsProcessing = 1 * time.Second

	BatchSizeQueueProgressProcessing    = 10
	BatchTimeoutQueueProgressProcessing = 3 * time.Second
)

// Имена очередей
const (
	QueueExpectationsProcessing = "expectations_processing"
	QueueProgressProcessing     = "progress_processing"
	QueueDeletionProcessing     = "deletion_processing"
)

// Ключи маршрутизации
const (
	RoutingKeyExpectationsProcessing = "process.expectation"
	RoutingKeyProgressProcessing     = "process.progress"
	RoutingKeyDeletionProcessing     = "delete.tasks"
)

const (
	FinalDLXExchangeExpectationsProcessing   = "expectations_processing_dlx"
	FinalDLQExpectationsProcessing           = "expectations_processing_dlq"
	FinalDLQRoutingKeyExpectationsProcessing = "expectations.dlq.key"

	FinalDLXExchangeProgressProcessing   = "progress_processing_dlx"
	FinalDLQProgressProcessing           = "progress_processing_dlq"
	FinalDLQRoutingKeyProgressProcessing = "progress.dlq.key"

	FinalDLXExchangeDeletionProcessing   = "deletion_processing_dlx"
	FinalDLQDeletionProcessing           = "deletion_processing_dlq"
	FinalDLQRoutingKeyDeletionProcessing = "deletion.dlq.key"
)

const MainExchange = "main_exchange"

const (
	RetryExchange = "shared_retry_exchange"
	WaitQueue     = "shared_wait_10s"
	RetryTTL      = 10000 // 10 секунд
)
