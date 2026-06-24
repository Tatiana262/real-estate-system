package outgoingport

import "errors"

var (
	ErrProxyBanned = errors.New("proxy banned by remote server")
	ErrNetworkFailure  = errors.New("network failure")
	ErrFatalRequest    = errors.New("fatal request error")
)