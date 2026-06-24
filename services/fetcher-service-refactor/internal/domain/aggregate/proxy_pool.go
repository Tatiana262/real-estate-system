package aggregate

import (
	"sync/atomic"

	"fetcher-service-refactor/internal/domain/entity"
	"fetcher-service-refactor/internal/domain/errorsx"
)

type ProxyPool struct {
	proxies []*entity.Proxy
	counter atomic.Uint64
}

func NewProxyPool(proxies []*entity.Proxy) (*ProxyPool, error) {
	if len(proxies) == 0 {
		return nil, errorsx.ErrEmptyProxyPool
	}

	return &ProxyPool{proxies: proxies}, nil
}

func (pool *ProxyPool) GetNextHealthy() (*entity.Proxy, error) {
	for i := 0; i < len(pool.proxies); i++ {
		idx := pool.counter.Add(1) % uint64(len(pool.proxies))
		proxy := pool.proxies[idx]

		if proxy.IsHealthy() {
			return proxy, nil
		}
	}
	return nil, errorsx.ErrNoHealthyProxies
}
