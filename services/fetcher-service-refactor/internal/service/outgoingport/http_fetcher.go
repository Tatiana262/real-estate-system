package outgoingport

import (
	"context"
	"fetcher-service-refactor/internal/domain/valueobject"
	"net/url"
)

type HttpFetcher interface {
	DoRequest(ctx context.Context, req valueobject.FetchTarget, proxyURL *url.URL) (*valueobject.FetchResult, error) // response or network error or error 403/429
}