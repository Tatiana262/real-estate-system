package fetcher

import "context"

type HTTPExecutor interface {
	DoHTTP(ctx context.Context, url string, method string, body []byte, headers map[string]string) ([]byte, error)
}