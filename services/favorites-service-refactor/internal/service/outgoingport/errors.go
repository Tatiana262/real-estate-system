package outgoingport

import "errors"

var (
	ErrDataUnprocessable = errors.New("data unprocessable")

	ErrStorageInfrastructureFailure = errors.New("storage-service failure")

	ErrDatabaseAccess = errors.New("database error")

	ErrFavoritesRecordAlreadyExists = errors.New("favorites record already exists")
)
