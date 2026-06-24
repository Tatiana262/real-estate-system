package errorsx

import "fmt"

var ErrProxyUrlValidation = fmt.Errorf("%w: invalid proxy url", ErrDomainValidation)