package rabbitmq

import "time"

const (
	PrefetchCountQueueRawListings = 100
	MaxRetriesQueueRawListings    = 3
)

const (
	BatchSizeQueueRawListingsConsumer    = 50
	BatchTimeoutQueueRawListingsConsumer = 5 * time.Second
)

// Имена очередей
const (
	QueueRawListings = "raw_listing"
)

// Ключи маршрутизации
const (
	RoutingKeyListings           = "listing.save"
	RoutingKeyRecomputeTask      = "task.recompute"
	RoutingKeyAttributesOnlyTask = "task.attributes_only"
	RoutingKeySkipTask           = "ping.object"
	// RoutingKeyNormalizationTasks = "normalization.task.process"
)

const (
	FinalDLXExchangeRawListings   = "raw_listing_dlx"
	FinalDLQRawListings           = "raw_listing_dlq"
	FinalDLQRoutingKeyRawListings = "listing.dlq.key"
)

const MainExchange = "main_exchange"

const (
	RetryExchange = "shared_retry_exchange"
	WaitQueue     = "shared_wait_10s"
	RetryTTL      = 10000 // 10 секунд
)
