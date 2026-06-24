package rabbitmq

import "time"

const (
	PrefetchCountQueueStoreObject = 100
	MaxRetriesQueueStoreObject    = 3

	PrefetchCountQueuePingObject = 200
	MaxRetriesQueuePingObject    = 3
)

const (
	BatchSizeQueueStoreObjectConsumer    = 50
	BatchTimeoutQueueStoreObjectConsumer = 5 * time.Second

	BatchSizeQueuePingObjectConsumer    = 100
	BatchTimeoutQueuePingObjectConsumer = 5 * time.Second
)

// Имена очередей
const (
	QueueStoreObject = "storage_queue_upsert"
	QueuePingObject  = "storage_queue_ping"
)

// Ключи маршрутизации
const (
	RoutingKeyStoreObject = "store.object"
	RoutingKeyPingObject  = "ping.object"

	RoutingKeyProgressProcessing     = "process.progress"
)

const (
	FinalDLXExchangeStoreObjects   = "store_objects_dlx"
	FinalDLQStoreObjects           = "store_objects_dlq"
	FinalDLQRoutingKeyStoreObjects = "store_objects.dlq.key"

	FinalDLXExchangePingObjects   = "ping_objects_dlx"
	FinalDLQPingObjects           = "ping_objects_dlq"
	FinalDLQRoutingKeyPingObjects = "ping_objects.dlq.key"
)

const MainExchange = "main_exchange"

const (
	RetryExchange = "shared_retry_exchange"
	WaitQueue     = "shared_wait_10s"
	RetryTTL      = 10000 // 10 секунд
)
