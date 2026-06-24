package outgoingport

import "errors"

var (
	ErrDataUnprocessable            = errors.New("data unprocessable")
	
	ErrStorageInfrastructureFailure = errors.New("storage-service failure")

	ErrDatabaseAccess        = errors.New("database error")
	ErrNotFound              = errors.New("campaign not found")
	ErrCampaignAlreadyExists = errors.New("campaign with these parameters already exists")

	ErrQueueInfrastructure = errors.New("queue infrastructure failure")
)
