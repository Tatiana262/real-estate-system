package errorsx

import "fmt"

var (
	ErrSourceValidation   = fmt.Errorf("%w: invalid value for source", ErrDomainValidation)
	ErrInvalidAdID        = fmt.Errorf("%w: invalid ad id", ErrDomainValidation)
	ErrEmptyRawData       = fmt.Errorf("%w: empty raw data", ErrDomainValidation)
	ErrStrategyValidation = fmt.Errorf("%w: invalid value for processing strategy", ErrDomainValidation)
	ErrStatusValidation   = fmt.Errorf("%w: invalid value for status", ErrDomainValidation)
	
)
