package collyadapter

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"realt-parser-service-refactor/internal/service/outgoingport"

	"github.com/gocolly/colly/v2"
	"github.com/gocolly/colly/v2/extensions"
)

const (
	fetcherTimeout     = 15 * time.Second
	httpRequestTimeout = 15 * time.Second
	sleepTime          = 300 * time.Millisecond
)

type CollyFetcherAdapter struct {
	collector *colly.Collector
}

func NewCollyFetcherAdapter() (*CollyFetcherAdapter, error) {
	c := colly.NewCollector(colly.AllowedDomains("realt.by"), colly.AllowURLRevisit())

	c.SetRequestTimeout(fetcherTimeout)

	err := c.Limit(&colly.LimitRule{
		DomainGlob:  "realt.by",
		Parallelism: 1,
		RandomDelay: 3 * time.Second,
	})
	if err != nil {
		return nil, fmt.Errorf("CollyFetcherAdapter: failed to set limit rule: %w", err)
	}

	extensions.RandomUserAgent(c)
	extensions.Referer(c)

	return &CollyFetcherAdapter{
		collector: c,
	}, nil
}

func (a *CollyFetcherAdapter) DoHTTP(ctx context.Context, url string, method string, body []byte, headers map[string]string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/119.0.0.0 Safari/537.36")
	req.Header.Set("Referer", "https://re.kufar.by/")

	// Используем клиент с таймаутом
	client := &http.Client{Timeout: httpRequestTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: local network error: %v", outgoingport.ErrFetchInfrastructureFailure, err)
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode >= http.StatusInternalServerError:
		return nil, fmt.Errorf("%w: server error %d", outgoingport.ErrFetchInfrastructureFailure, resp.StatusCode)
	case resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusLocked:
		return nil, fmt.Errorf("%w: rate limit %d", outgoingport.ErrRateLimit, resp.StatusCode)
	case resp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("%w: unexpected status %d", outgoingport.ErrUnexpectedStatus, resp.StatusCode)
	}

	// ИСПРАВЛЕНО ЧТЕНИЕ ТЕЛА
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("%w: body read failed: %v", outgoingport.ErrFetchInfrastructureFailure, err)
	}

	// Искусственная задержка (чтобы не забанили)
	time.Sleep(sleepTime)

	return respBody, nil
}
