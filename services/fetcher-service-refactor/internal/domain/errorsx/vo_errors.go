package errorsx

import "fmt"

// value-object errors
var (
	ErrFetchTargetUrlValidation = fmt.Errorf("%w: invalid value for target url", ErrDomainValidation)
)
