package errorsx

import (
	"fmt"
)

// entity base errors
var ErrEntityIdRequired = fmt.Errorf("%w: id is empty", ErrDomainValidation)

// entity RawListing errors
var (
	ErrRawListingParsedAtValidation = fmt.Errorf("%w: invalid value for parsed at", ErrDomainValidation)
	ErrRawListingRawDataValidation  = fmt.Errorf("%w: invalid value for raw data", ErrDomainValidation)
)
