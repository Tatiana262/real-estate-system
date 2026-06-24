package rest

import (
	"api-gateway/internal/contextkeys"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
)

// CreateProxy создает универсальный обратный прокси
// Он берет путь изначального запроса и добавляет к нему префикс
func CreateProxy(targetURL, pathPrefix string) http.Handler {
	target, err := url.Parse(targetURL)
	if err != nil {
		log.Fatalf("Invalid target URL: %v", err)
	}


	proxy := &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(target)

			pr.Out.URL.Path = pathPrefix + pr.In.URL.Path

			pr.SetXForwarded()

			traceID := contextkeys.TraceIDFromContext(pr.In.Context())
			if traceID != "" {
				pr.Out.Header.Set("X-Trace-ID", traceID)
			}
		},
	}

	return proxy
}


func CreateSSEProxy(targetURL, pathPrefix string) http.Handler {
	target, err := url.Parse(targetURL)
	if err != nil {
		log.Fatalf("Invalid target URL: %v", err)
	}

	proxy := &httputil.ReverseProxy{
		// -1 означает: сбрасывать данные клиенту мгновенно после получения байтов от бэкенда
		FlushInterval: -1, 

		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(target)
			pr.Out.URL.Path = pathPrefix + pr.In.URL.Path
			pr.SetXForwarded()

			traceID := contextkeys.TraceIDFromContext(pr.In.Context())
			if traceID != "" {
				pr.Out.Header.Set("X-Trace-ID", traceID)
			}

			// заголовки, критичные для удержания SSE соединения
			pr.Out.Header.Set("Connection", "keep-alive")
			pr.Out.Header.Set("Accept", "text/event-stream")
			pr.Out.Header.Set("Cache-Control", "no-cache")
		},
	}

	return proxy
}