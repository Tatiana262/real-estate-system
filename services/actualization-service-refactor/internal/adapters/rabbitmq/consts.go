package rabbitmq

const (
	ACTUALIZE_ARCHIVED = 1
	ACTUALIZE_ACTIVE   = 2
	FIND_NEW_OBJECTS   = 3
	ACTUALIZE_OBJECT   = 4
)


const (
	KufarRoutingKeyLinkProcessing   = "kufar.process.link"
	KufarRoutingKeyTaskProcessing = "kufar.process.task"
)

const (
	RealtRoutingKeyLinkProcessing   = "realt.process.link"
	RealtRoutingKeyTaskProcessing = "realt.process.task"
)

const RoutingKeyExpectationsProcessing = "process.expectation"

const RoutingKeyDeleteTasks = "delete.tasks"

const MainExchange = "main_exchange"