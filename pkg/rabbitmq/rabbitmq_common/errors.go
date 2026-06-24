package rabbitmq_common

import "errors"

var (
	ErrFatal   = errors.New("fatal non-retryable message error")
	ErrRequeue = errors.New("graceful shutdown interrupted processing")
)
