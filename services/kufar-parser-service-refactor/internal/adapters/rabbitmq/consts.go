package rabbitmq

const (
	MaxPriorityQueueLinkProcessing = 4
 	PrefetchCountQueueLinkProcessing = 20
	MaxRetriesQueueLinkProcessing = 3
)

const (
	PrefetchCountQueueTaskProcessing = 7
	MaxRetriesQueueTaskProcessing = 3
)
// Имена очередей
const (
	QueueLinkProcessing = "link_processing_kufar"
	QueueTaskProcessing = "task_processing_kufar"
	// QueueRawListings    = "raw_listing"
)

// Ключи маршрутизации
const (
	RoutingKeyLinkProcessing   = "kufar.process.link"
	RoutingKeyTaskProcessing = "kufar.process.task"
	RoutingKeyListings    = "listing.save"

	RoutingKeyExpectationsProcessing = "process.expectation"
)

const (
	FinalDLXExchangeLinkProcessing   = "link_processing_dlx"
	FinalDLQLinkProcessing           = "link_processing_dlq"
	FinalDLQRoutingKeyLinkProcessing = "link.dlq.key"

	FinalDLXExchangeTaskProcessing    = "task_processing_dlx"
	FinalDLQTaskProcessing            = "task_processing_dlq"
	FinalDLQRoutingKeyTaskProcessing  = "task.dlq.key"
)

const MainExchange = "main_exchange"

const (
	RetryExchange = "shared_retry_exchange"
	WaitQueue     = "shared_wait_10s"
	RetryTTL      = 10000 // 10 секунд
)
