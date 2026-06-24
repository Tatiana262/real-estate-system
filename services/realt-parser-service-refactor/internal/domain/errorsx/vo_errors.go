package errorsx

import (
	"fmt"
)

// value-object errors
var (
	ErrLocationValidation                 = fmt.Errorf("%w: invalid value for location", ErrDomainValidation)
	ErrCategoryValidation                 = fmt.Errorf("%w: invalid value for category", ErrDomainValidation)
	ErrSourceTypeValidation               = fmt.Errorf("%w: invalid value for source type", ErrDomainValidation)
	ErrSearchSourceProgressTimeValidation = fmt.Errorf("%w: invalid time value for search source progress", ErrDomainValidation)
	ErrStatusValidation                   = fmt.Errorf("%w: invalid value for status", ErrDomainValidation)
	ErrLinkInfoListedAtValidation         = fmt.Errorf("%w: invalid value for listed at", ErrDomainValidation)
	ErrLinkInfoAdIdValidation             = fmt.Errorf("%w: invalid value for adId", ErrDomainValidation)
	ErrLinkInfoUrlValidation			  = fmt.Errorf("%w: invalid value for url", ErrDomainValidation)
	ErrReportSearchesCompletedValidation  = fmt.Errorf("%w: invalid value for searches completed", ErrDomainValidation)
	ErrReportNewLinksFoundValidation      = fmt.Errorf("%w: invalid value for new links found", ErrDomainValidation)
)
