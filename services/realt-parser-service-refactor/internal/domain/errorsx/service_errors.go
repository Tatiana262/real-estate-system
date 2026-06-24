package errorsx

import (
	"fmt"
)

var (
	ErrSearchCriteriaNotFound = fmt.Errorf("%w: search criteria not found", ErrDomainLogic)
	ErrLastRunTimeNotFound    = fmt.Errorf("%w: last run time not found", ErrDomainLogic)
)
