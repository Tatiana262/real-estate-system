package errorsx

import "fmt"

var (
	ErrEmptyProxyPool   = fmt.Errorf("%w: proxy pool is empty", ErrDomainValidation)
	ErrNoHealthyProxies = fmt.Errorf("%w: all proxies are currently banned or unavailable", ErrDomainLogic)
)
