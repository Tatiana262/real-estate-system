package incomingport

import (
	"context"
	"fetcher-service-refactor/internal/domain/valueobject"
)

type ProxyFetcher interface {
	Execute(ctx context.Context, target valueobject.FetchTarget) (*valueobject.FetchResult, error)
}