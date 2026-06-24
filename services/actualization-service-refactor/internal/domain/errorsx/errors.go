package errorsx

import (
	"errors"
	"fmt"
)

var ErrDomainValidation = errors.New("domain validation error") // fmt.Errorf("%w: id is empty", ErrDomainValidation)

var (
	ErrInvalidInterval   = fmt.Errorf("%w: interval must be greater than zero", ErrDomainValidation)
	ErrEmptyTargetFields = fmt.Errorf("%w: source, category and location cannot be empty", ErrDomainValidation)
	ErrUnknownStrategy   = fmt.Errorf("%w: unknown parsing strategy", ErrDomainValidation)
	ErrInvalidBatchSize  = fmt.Errorf("%w: invalid batch size", ErrDomainValidation)

	ErrSourceValidation = fmt.Errorf("%w: invalid value for source", ErrDomainValidation)
	ErrCampaignInactive = fmt.Errorf("%w: cannot execute inactive campaign", ErrDomainValidation)

	ErrForbidden             = errors.New("access forbidden")
	ErrCooldownActive        = errors.New("manual run is on cooldown, try again later")
)
