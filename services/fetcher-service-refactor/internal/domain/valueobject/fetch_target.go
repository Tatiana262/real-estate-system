package valueobject

import (
	"net/http"

	"fetcher-service-refactor/internal/domain/errorsx"
)

type FetchTarget struct {
	URL     string
	Method  string
	Body    []byte
	Headers map[string]string
}

func NewFetchTarget(url, method string, body []byte, headers map[string]string) (FetchTarget, error) {
	if url == "" {
		return FetchTarget{}, errorsx.ErrFetchTargetUrlValidation
	}
	if method == "" {
		method = http.MethodGet
	}

	return FetchTarget{
		URL:     url,
		Method:  method,
		Body:    body,
		Headers: headers,
	}, nil
}
