package grpcadapter

import (
	"context"
	"errors"
	"fetcher-service-refactor/internal/adapters/incomingport"
	"fetcher-service-refactor/internal/contextkeys"
	"fetcher-service-refactor/internal/domain/errorsx"
	"fetcher-service-refactor/internal/domain/valueobject"
	"fetcher-service-refactor/internal/service/outgoingport"
	"real-estate-system/pkg/fetcher_grpc"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type FetcherHandler struct {
	fetcher_grpc.UnimplementedFetcherServiceServer
	service incomingport.ProxyFetcher
}

func NewFetcherHandler(service incomingport.ProxyFetcher) *FetcherHandler {
	return &FetcherHandler {
		service: service,
	}
}

func (s *FetcherHandler) Fetch(ctx context.Context, req *fetcher_grpc.FetchRequest) (*fetcher_grpc.FetchResponse, error) {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"handler": "FetcherHandler",
		"req_url": req.GetUrl(),
		"req_method": req.GetMethod(),
	})
	
	target, err := valueobject.NewFetchTarget(req.GetUrl(), req.GetMethod(), req.GetBody(), req.GetHeaders())
	if err != nil {
		logger.Error(ctx, "Failed to create fetch target", err, nil)
		return nil, status.Errorf(codes.InvalidArgument, "failed to create fetch target: %v", err)
	}
	
	result, err := s.service.Execute(ctx, target)
	if err != nil {
		switch {
		case errors.Is(err, outgoingport.ErrProxyBanned) || errors.Is(err, errorsx.ErrNoHealthyProxies): // Все прокси в бане (403/429)
			logger.Error(ctx, "All proxies are banned", err, nil)
			return nil, status.Errorf(codes.ResourceExhausted, "all proxies are banned: %v", err)

		case errors.Is(err, outgoingport.ErrNetworkFailure):	// Все прокси упали по сети (502/504)
			logger.Error(ctx, "All proxies are unavailable", err, nil)
			return nil, status.Errorf(codes.Unavailable, "all proxies are unavailable: %v", err)

		case errors.Is(err, outgoingport.ErrFatalRequest): // кривой запрос
			logger.Error(ctx, "Malformed request", err, nil)
			return nil, status.Errorf(codes.InvalidArgument, "malformed request: %v", err)
		}

		logger.Error(ctx, "Internal fetcher error", err, nil)
		// внутренняя проблема fetcher-service
		return nil, status.Errorf(codes.Internal, "internal fetcher error: %v", err)
	}

	return &fetcher_grpc.FetchResponse{
		StatusCode: int32(result.StatusCode),
		Body: result.Body,
		Headers: result.Headers,
	}, nil
}