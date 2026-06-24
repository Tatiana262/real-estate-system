package proxyadapter

import (
	"bytes"
	"context"
	"fmt"
	"kufar-parser-service-refactor/internal/adapters/fetcher"
	"kufar-parser-service-refactor/internal/contextkeys"
	"kufar-parser-service-refactor/internal/domain/entity"
	"kufar-parser-service-refactor/internal/service/outgoingport"
	"net/http"
	"strconv"
	"time"

	"github.com/PuerkitoBio/goquery"
)

const nextDataScriptSelector = "script#__NEXT_DATA__"

func getURL(adId int64) string {
	return fmt.Sprintf("https://re.kufar.by/vi/%d", adId)
}

func (a *ProxyFetcherAdapter) FetchDetails(ctx context.Context, adId int64) (*entity.RawListing, error) {
	
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"adapter":     "ProxyFetcherAdapter",
		"method":      "FetchDetails",
		"ad_id": 		adId,
	})

	url := getURL(adId)
	fetchResp, err := a.callFetcher(ctx, url, "GET", nil, nil)
	if err != nil {
		// Сетевая ошибка - ретрай
		logger.Error(ctx, "Fetcher service call failed", err, outgoingport.Fields{"url": url})
		return nil, err
	}

	if fetchResp.StatusCode == http.StatusNotFound || fetchResp.StatusCode == http.StatusGone {
		lst, err := entity.NewRawArchivedListing(strconv.FormatInt(adId, 10), time.Now())
		if err != nil {
			// Ошибка валидации домена -> Фатальная (DLX)
			return nil, fmt.Errorf("failed to create archived listing: %w", err)
		}
		return lst, nil
	}
	
	switch {
	case fetchResp.StatusCode >= http.StatusInternalServerError: // Куфар лежит. Ретраить с небольшой задержкой
		return nil, fmt.Errorf("%w: Kufar returned status %d", outgoingport.ErrFetchInfrastructureFailure, fetchResp.StatusCode)
	case fetchResp.StatusCode != http.StatusOK:	// Ретраить бессмысленно.
		return nil, fmt.Errorf("%w: Kufar returned unexpected status %d", outgoingport.ErrUnexpectedStatus, fetchResp.StatusCode)
	}
	

	// Ошибка шлюза/сервера - ретрай
	// 504 (Gateway Timeout) - прокси пытался достучаться до kufar, но kufar сбросил соединение или игнорирует IP
	// 502 (Bad Gateway) - прокси пытался достучаться до kufar, но kufar мгновенно разорвал соединение или DNS-сервер прокси не смог найти адрес kufar
	
	// switch {
	// case fetchResp.StatusCode >= http.StatusInternalServerError:	// 500, 502, 503, 504 — fallback
	// 	return nil, fmt.Errorf("%w: remote server returned status %d", outgoingport.ErrFetchInfrastructureFailure, fetchResp.StatusCode)
	// case fetchResp.StatusCode == http.StatusNotFound || fetchResp.StatusCode == http.StatusGone:
	// 	lst, err := entity.NewRawArchivedListing(strconv.FormatInt(adId, 10), time.Now())
	// 	if err != nil {
	// 		// Ошибка валидации домена -> Фатальная (DLX)
	// 		return nil, fmt.Errorf("failed to create archived listing: %w", err)
	// 	}
	// 	return lst, nil
	// case fetchResp.StatusCode == http.StatusForbidden || fetchResp.StatusCode == http.StatusTooManyRequests:
	// 	return nil, fmt.Errorf("%w: blocked by remote server %d", outgoingport.ErrRateLimit, fetchResp.StatusCode)
	// case fetchResp.StatusCode != http.StatusOK:
	// 	logger.Error(ctx, "Kufar API returned non-200 status", nil, outgoingport.Fields{
	// 		"url":    url,
	// 		"status": fetchResp.StatusCode,
	// 	})
	// 	// 400 Bad Request и т.д. Ретрай тут не поможет -> Фатальная (DLX)
	// 	return nil, fmt.Errorf("%w: returned status %d for url %s", outgoingport.ErrUnexpectedStatus, fetchResp.StatusCode, url)
	// }
	

	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(fetchResp.Body))
	if err != nil {
		// HTML не распарсился -> Фатальная (DLX)
		return nil, fmt.Errorf("%w: failed to parse HTML: %v", outgoingport.ErrDataUnprocessable, err)
	}

	rawJson := doc.Find(nextDataScriptSelector).First().Text()
	if rawJson == "" {
		logger.Warn(ctx, "Could not find __NEXT_DATA__ JSON on the page", outgoingport.Fields{"url": url})
		// Верстка сайта поменялась! Ретрай бессмысленен -> Фатальная (DLX)
		return nil, fmt.Errorf("%w: __NEXT_DATA__ JSON not found", outgoingport.ErrDataUnprocessable)
	}

	rec, err := fetcher.ToRawListing(ctx, rawJson, logger)
	if err != nil {
		logger.Error(ctx, "Failed to map response to domain record", err, nil)
		// Ошибка маппинга JSON в доменную сущность -> Фатальная (DLX)
		return nil, fmt.Errorf("mapping failed: %w", err)
	}

	return rec, nil
}
