package entity

import (
	"fetcher-service-refactor/internal/domain/errorsx"
	"fmt"
	"net/url"
	"sync/atomic"
	"time"
)

// Proxy - доменная сущность
type Proxy struct {
	url        *url.URL
	limiter    chan struct{} // Семафор для ограничения параллельных запросов
	banTimeout time.Duration

	isBanned atomic.Bool
	bannedAt atomic.Value // time.Time
}

func (p *Proxy) URL() *url.URL { return p.url }
func (p *Proxy) LimiterChan() chan<- struct{} {	return p.limiter }
func (p *Proxy) ReleaseWaitChan() <-chan struct{} { return p.limiter }
func (p *Proxy) BanTimeout() time.Duration { return p.banTimeout }

func NewProxy(urlStr string, banTimeout time.Duration) (*Proxy, error) {
	u, err := url.Parse(urlStr)
		if err != nil {
			return nil, fmt.Errorf("entity validation error: %w", errorsx.ErrProxyUrlValidation)
		}
	p := &Proxy{
		url:        u,
		limiter:    make(chan struct{}, 1),
		banTimeout: banTimeout,
	}
	p.bannedAt.Store(time.Time{})
	return p, nil
}

func (p *Proxy) IsHealthy() bool {
	if !p.isBanned.Load() {
		return true
	}
	// Проверяем, не истек ли бан
	bannedTime := p.bannedAt.Load().(time.Time)
	if time.Since(bannedTime) > p.banTimeout {
		p.isBanned.Store(false) // Бан истек, прокси снова здоров
		return true
	}
	return false
}

func (p *Proxy) MarkAsBanned() {
	p.bannedAt.Store(time.Now())
	p.isBanned.Store(true)
}