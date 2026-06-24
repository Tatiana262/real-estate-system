package proxyadapter

import (
	"context"
	"fmt"
	"net/http"
	"real-estate-system/pkg/fetcher_grpc"
	"time"

	"realt-parser-service-refactor/internal/adapters/fetcher"
	"realt-parser-service-refactor/internal/contextkeys"
	"realt-parser-service-refactor/internal/service/outgoingport"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const fetcherTimeout = 7 * time.Minute

type ProxyFetcherAdapter struct {
	client fetcher_grpc.FetcherServiceClient
}

func NewProxyFetcherAdapter(conn grpc.ClientConnInterface) *ProxyFetcherAdapter {
	return &ProxyFetcherAdapter{
		client: fetcher_grpc.NewFetcherServiceClient(conn),
	}
}

func (a *ProxyFetcherAdapter) callFetcher(ctx context.Context, url string, method string, body []byte, headers map[string]string) (*fetcher.FetchResponse, error) {
	traceID := contextkeys.TraceIDFromContext(ctx)
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"adapter": "ProxyFetcherAdapter",
		"method":  "callFetcher",
	})

	fetchCtx, cancel := context.WithTimeout(ctx, fetcherTimeout)
	defer cancel() // Обязательно, чтобы не было утечек

	md := metadata.Pairs("x-trace-id", traceID)
	fetchCtx = metadata.NewOutgoingContext(fetchCtx, md)

	grpcReq := &fetcher_grpc.FetchRequest{
		Url:     url,
		Method:  method,
		Body:    body,
		Headers: headers,
	}

	grpcResp, err := a.client.Fetch(fetchCtx, grpcReq)
	if err != nil {
		logger.Error(ctx, "Fetcher service call failed", err, nil)

		// Анализируем код ошибки gRPC
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.ResourceExhausted:
				return nil, fmt.Errorf("%w: %v", outgoingport.ErrRateLimit, err)
			case codes.InvalidArgument:
				return nil, fmt.Errorf("%w: %v", outgoingport.ErrDataUnprocessable, err)
			}
		}

		// временный сбой инфраструктуры
		return nil, fmt.Errorf("%w: %v", outgoingport.ErrFetchInfrastructureFailure, err)
	}

	return &fetcher.FetchResponse{
		StatusCode: int(grpcResp.StatusCode),
		Body:       grpcResp.Body,
		Headers:    grpcResp.Headers,
	}, nil
}

func (a *ProxyFetcherAdapter) DoHTTP(ctx context.Context, url string, method string, body []byte, headers map[string]string) ([]byte, error) {
	fetchResp, err := a.callFetcher(ctx, url, method, body, headers)
	if err != nil {
		return nil, err
	}

	switch {
	case fetchResp.StatusCode >= http.StatusInternalServerError:
		return nil, fmt.Errorf("%w: Realt returned status %d", outgoingport.ErrFetchInfrastructureFailure, fetchResp.StatusCode)
	case fetchResp.StatusCode == http.StatusNotFound || fetchResp.StatusCode == http.StatusGone:
		return nil, fmt.Errorf("%w: %d", outgoingport.ErrNotFound, fetchResp.StatusCode)
	case fetchResp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("%w: Realt returned unexpected status %d", outgoingport.ErrUnexpectedStatus, fetchResp.StatusCode)
	}

	return fetchResp.Body, nil
}
