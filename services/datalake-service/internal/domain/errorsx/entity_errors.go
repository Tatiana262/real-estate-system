package errorsx

import "fmt"

var ErrListingVersionIdEmpty = fmt.Errorf("%w: invalid value for listing version id", ErrDomainValidation)