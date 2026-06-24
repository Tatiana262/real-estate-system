package outgoingport

import (
	"errors"
	"fmt"

	"task-service-refactor/internal/domain/errorsx"
)

var (
	ErrDatabaseAccess    = errors.New("database error")
	ErrDataUnprocessable = errors.New("data unprocessable")

	ErrNotFound = fmt.Errorf("%w: task not found", errorsx.ErrDomainLogic)
)
