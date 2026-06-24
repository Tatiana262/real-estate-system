package aggregate

import (
	"fmt"
	"strings"
	"time"

	"fetcher-service-refactor/internal/domain/entity"
	"fetcher-service-refactor/internal/domain/errorsx"
)


func BuildProxyPoolFromStrings(proxyStrs []string, banTimeout time.Duration) (*ProxyPool, error) {
	proxies := make([]*entity.Proxy, 0, len(proxyStrs))
	
	for _, proxyLine := range proxyStrs {
		// Очищаем от пробелов на всякий случай
		proxyLine = strings.TrimSpace(proxyLine)
		if proxyLine == "" {
			continue // Игнорируем пустые строки
		}

		// Разделяем строку ip:port:user:pass
		parts := strings.Split(proxyLine, ":")
		if len(parts) != 4 {
			return nil, fmt.Errorf("%w: invalid proxy format in line: %s (expected ip:port:user:pass)", errorsx.ErrDomainValidation, proxyLine)
		}

		ip := parts[0]
		port := parts[1]
		user := parts[2]
		pass := parts[3]

		proxyURL := fmt.Sprintf("http://%s:%s@%s:%s", user, pass, ip, port)
		proxy, err := entity.NewProxy(proxyURL, banTimeout)
		if err != nil {
			return nil, fmt.Errorf("failed to create proxy: %w", err)
		}
		
		proxies = append(proxies, proxy)
	}

	// Делегируем создание Агрегата его основному конструктору (для проверки инвариантов)
	return NewProxyPool(proxies)
}
