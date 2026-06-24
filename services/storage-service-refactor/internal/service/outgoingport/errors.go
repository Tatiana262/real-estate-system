package outgoingport

import "errors"

var (
	ErrQueuePublishFailure = errors.New("queue publish failure")
	ErrDatabaseAccess      = errors.New("database error")
)

var (
	ErrDataUnprocessable = errors.New("data unprocessable")
)

var (
	ErrListingNotFound = errors.New("listing not found")
)