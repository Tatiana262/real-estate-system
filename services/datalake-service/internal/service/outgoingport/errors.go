package outgoingport

import "errors"

var (
	ErrQueuePublishFailure = errors.New("queue publish failure")
	ErrDatabaseAccess = errors.New("database error")
)

var (
	ErrDataUnprocessable = errors.New("data unprocessable")
	ErrCorruptDataInDB = errors.New("corrupt data found in database for ad")
)


