package valueobject

type FetchResult struct {
	StatusCode int
	Body       []byte
	Headers    map[string]string
}

func NewFetchResult(statusCode int, body []byte, headers map[string]string) FetchResult {
	return FetchResult{
		StatusCode: statusCode,
		Body:       body,
		Headers:    headers,
	}
}