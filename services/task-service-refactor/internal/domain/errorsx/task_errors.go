package errorsx

import (
	"errors"
	"fmt"
)

var (
	ErrDomainValidation = errors.New("domain validation error")
	ErrDomainLogic      = errors.New("domain logic error")
)

var (
	ErrInvalidStatusTransition = fmt.Errorf("%w: invalid status transition", ErrDomainLogic)
	ErrTaskAlreadyFinished     = fmt.Errorf("%w: cannot update finished task", ErrDomainLogic)
	ErrTaskNotStartedYet   = fmt.Errorf("%w: task is still pending, cannot accept progress", ErrDomainLogic) 
	
	ErrCannotDeleteRunningTask = fmt.Errorf("%w: cannot delete running task", ErrDomainLogic)
	ErrForbidden               = fmt.Errorf("%w: operation forbidden for user", ErrDomainLogic)
	ErrNegativeCounter         = fmt.Errorf("%w: counter value cannot be negative", ErrDomainValidation)
	ErrOriginValidation        = fmt.Errorf("%w: invalid value for origin", ErrDomainValidation)
	ErrStatusValidation        = fmt.Errorf("%w: invalid value for status", ErrDomainValidation)
)
