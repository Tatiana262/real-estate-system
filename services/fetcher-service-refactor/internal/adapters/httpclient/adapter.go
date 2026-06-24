package httpclient

import (
	"bytes"
	"context"
	"errors"
	"fetcher-service-refactor/internal/contextkeys"
	"fetcher-service-refactor/internal/domain/valueobject"
	"fetcher-service-refactor/internal/service/outgoingport"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sync"
	"time"
)

const (
	RequestTimeout = 60 * time.Second
	TCPConnectionTimeout = 15 * time.Second
	ConnectionKeepAliveTimeout = 60 * time.Second
	TLSHandshakeTimeout = 15 * time.Second
	GetResponseTimeout = 20 * time.Second
)

type HttpClient struct {
	client         *http.Client
	transportCache sync.Map // Кэш: proxyURL (string) -> *http.Transport
	requestTimeout time.Duration
}

func NewHttpClient() *HttpClient {
	client := &http.Client{
		Timeout: RequestTimeout, // Общий таймаут на весь запрос
	}

	return &HttpClient{
		client:         client,
		requestTimeout: RequestTimeout,
	}
}


// getTransport получает транспорт из кэша или создает новый
func (c *HttpClient) getTransport(proxyURL *url.URL) *http.Transport {
	proxyStr := proxyURL.String()
	
	// Пытаемся быстро взять из кэша
	if transport, ok := c.transportCache.Load(proxyStr); ok {
		return transport.(*http.Transport)
	}
	
	// Если в кэше нет - создаем и сохраняем
	newTransport := &http.Transport{
		Proxy: http.ProxyURL(proxyURL),
		// Дополнительные таймауты для надежности
		DialContext: (&net.Dialer{
			Timeout:   TCPConnectionTimeout, // Время на установку TCP-соединения
			KeepAlive: ConnectionKeepAliveTimeout,
		}).DialContext,
		TLSHandshakeTimeout:   TLSHandshakeTimeout, // Время на TLS
		ResponseHeaderTimeout: GetResponseTimeout, // Время ожидания заголовков ответа
	}
	
	c.transportCache.Store(proxyStr, newTransport)
	return newTransport
}


func (c *HttpClient) DoRequest(ctx context.Context, req valueobject.FetchTarget, proxyURL *url.URL) (*valueobject.FetchResult, error) {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"adapter": "NewHttpClient",
		"method": "DoRequest",
		"proxy_url": proxyURL.String(),
		"target_url": req.URL,
		"http_method": req.Method,
	})

	var bodyReader io.Reader
	if len(req.Body) > 0 {
		bodyReader = bytes.NewReader(req.Body)
	}
	httpReq, err := http.NewRequestWithContext(ctx, req.Method, req.URL, bodyReader) // нет смысл ретраить, если невалидный url или http method
	if err != nil {
		logger.Error(ctx, "failed to create request", err, nil)
		return nil, fmt.Errorf("%w: failed to create request: %v", outgoingport.ErrFatalRequest, err)
	}

	logger.Debug(ctx, "Do request via proxy", nil)

	// Установка заголовков (User-Agent и т.д.)
	setHeaders(httpReq, req)

	c.client.Transport = c.getTransport(proxyURL)

	httpResp, err := c.client.Do(httpReq)	
	if err != nil {						// проблема с прокси
		if errors.Is(err, context.Canceled) {
			return nil, err
		}
		logger.Error(ctx, "network error", err, nil)
		return nil, fmt.Errorf("%w: network error: %v", outgoingport.ErrNetworkFailure, err)	// ретраим другой прокси
	}
	defer httpResp.Body.Close()

	switch {
	case httpResp.StatusCode == http.StatusForbidden || httpResp.StatusCode == http.StatusTooManyRequests || httpResp.StatusCode == http.StatusLocked:
		logger.Warn(ctx, "Proxy banned", outgoingport.Fields{
			"status_code": httpResp.StatusCode,
		})
		return nil, fmt.Errorf("%w: status %d", outgoingport.ErrProxyBanned, httpResp.StatusCode)

	case httpResp.StatusCode == http.StatusBadGateway || httpResp.StatusCode == http.StatusGatewayTimeout:
		logger.Warn(ctx, "Proxy request to remote server failed", outgoingport.Fields{
			"status_code": httpResp.StatusCode,
		})
		return nil, fmt.Errorf("%w: status %d", outgoingport.ErrNetworkFailure, httpResp.StatusCode)
	}

	bodyBytes, err := io.ReadAll(httpResp.Body)
	if err != nil {
		logger.Error(ctx, "failed to read response body", err, nil)
		return nil, fmt.Errorf("%w: failed to read response body: %v", outgoingport.ErrNetworkFailure, err)
	}

	res := valueobject.NewFetchResult(httpResp.StatusCode, bodyBytes, extractHeaders(httpResp))
	return &res, nil
}

// 502/504 - Виноват участок сети от Прокси до Куфара.
// 403/429 - Виноват IP-адрес прокси, Куфар его забанил.
// 500/503 - Виноват сам Куфар // лучше пойти на ретраи из kufar