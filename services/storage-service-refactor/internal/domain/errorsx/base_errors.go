package errorsx

import "errors"

var ErrDomainValidation = errors.New("domain validation error")
var ErrDomainLogic = errors.New("domain logic error")

var ErrFiltersValidation = errors.New("invalid filters values")