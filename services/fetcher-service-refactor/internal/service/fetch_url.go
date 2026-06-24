package service

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"fetcher-service-refactor/internal/contextkeys"
	"fetcher-service-refactor/internal/domain/aggregate"
	"fetcher-service-refactor/internal/domain/entity"
	"fetcher-service-refactor/internal/domain/valueobject"
	"fetcher-service-refactor/internal/service/outgoingport"
)

const MaxRetries = 10

type FetchURLService struct {
	pool       *aggregate.ProxyPool
	httpClient outgoingport.HttpFetcher
	delay      time.Duration
}

func NewFetchURLService(pool *aggregate.ProxyPool, httpClient outgoingport.HttpFetcher, delay time.Duration) *FetchURLService {
	return &FetchURLService{
		pool: pool,
		httpClient: httpClient,
		delay: delay,
	}
}

func (s *FetchURLService) Execute(ctx context.Context, target valueobject.FetchTarget) (*valueobject.FetchResult, error) {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"service": "FetchURLService",
		"target_url": target.URL,
		"target_method": target.Method,
	})
	

	var lastErr error

	for i := 0; i < MaxRetries; i++ {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		proxy, err := s.pool.GetNextHealthy()
		if err != nil {
			logger.Error(ctx, "Failed to get healthy proxy", err, nil)
			return nil, fmt.Errorf("failed to get healthy proxy: %w", err) // Если даже ни одной попытки не сделали
		}

		select {
		case proxy.LimiterChan() <- struct{}{}:
		case <-ctx.Done():
			return nil, ctx.Err()
		}

		resp, reqErr := s.httpClient.DoRequest(ctx, target, proxy.URL())
		go s.releaseProxyWithDelay(proxy)

		if reqErr == nil {
			return resp, nil
		}

		// Сохраняем последнюю ошибку
		lastErr = reqErr

		switch {
		case errors.Is(reqErr, outgoingport.ErrProxyBanned):	
			proxy.MarkAsBanned()
			continue // Ретрай с другим прокси

		case errors.Is(reqErr, outgoingport.ErrNetworkFailure):
			continue

		case errors.Is(reqErr, outgoingport.ErrFatalRequest) || errors.Is(reqErr, context.Canceled): // Ретраи не помогут
			return nil, reqErr
		
		}
		
	}

	// Если исчерпали все попытки, возвращаем последнюю ошибку
	return nil, fmt.Errorf("all retries exhausted: %w", lastErr)
}

func (s *FetchURLService) releaseProxyWithDelay(proxy *entity.Proxy) {
	randFactor := 0.5 + rand.Float64()
	time.Sleep(time.Duration(float64(s.delay) * randFactor))
	<-proxy.ReleaseWaitChan()
}
