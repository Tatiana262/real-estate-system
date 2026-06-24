package proxyadapter

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"kufar-parser-service-refactor/internal/adapters/fetcher"
	"kufar-parser-service-refactor/internal/contextkeys"
	"kufar-parser-service-refactor/internal/domain/valueobject"
	"kufar-parser-service-refactor/internal/service/outgoingport"
)


func (a *ProxyFetcherAdapter) FetchSingleSourceLinks(
	ctx context.Context,
	category valueobject.Category,
	location valueobject.Location,
	sourceType valueobject.SourceType,
	handle outgoingport.FetchHandler,
) error {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"adapter":     "ProxyFetcherAdapter",
		"method":      "FetchSingleSourceLinks",
		"source_type": sourceType,
	})

	fetchParams, err := fetcher.GetParamsForSingleSource(category, location, sourceType)
	if err != nil {
		logger.Error(ctx, "Error while getting fetch params", err, nil)
		return err
	}

	for {
		select {
		case <-ctx.Done():
			logger.Warn(ctx, "Context cancelled, stopping pagination", nil)
			return ctx.Err()
		default:
		}

		targetURL, err := fetcher.BuildURLFromParams(fetchParams)
		if err != nil {
			return fmt.Errorf("%w: failed to build url: %v", outgoingport.ErrDataUnprocessable, err)
		}

		fetchResp, err := a.callFetcher(ctx, targetURL, "GET", nil, nil)
		if err != nil {
			logger.Error(ctx, "Fetcher service call failed", err, outgoingport.Fields{"url": targetURL})
			return err
		}


		switch {
		case fetchResp.StatusCode >= http.StatusInternalServerError:
			return fmt.Errorf("%w: Kufar returned status %d", outgoingport.ErrFetchInfrastructureFailure, fetchResp.StatusCode)
		case fetchResp.StatusCode != http.StatusOK:
			return fmt.Errorf("%w: Kufar returned unexpected status %d", outgoingport.ErrUnexpectedStatus, fetchResp.StatusCode)
		}

		// switch {
		// case fetchResp.StatusCode >= http.StatusInternalServerError:	// 500, 502, 503, 504 — fallback
		// 	return fmt.Errorf("%w: remote server returned status %d", outgoingport.ErrFetchInfrastructureFailure, fetchResp.StatusCode)
		// case fetchResp.StatusCode == http.StatusForbidden || fetchResp.StatusCode == http.StatusTooManyRequests:
		// 	return fmt.Errorf("%w: blocked by remote server %d", outgoingport.ErrRateLimit, fetchResp.StatusCode)
		// case fetchResp.StatusCode != http.StatusOK:
		// 	logger.Error(ctx, "Kufar API returned non-200 status", nil, outgoingport.Fields{
		// 		"url":    targetURL,
		// 		"status": fetchResp.StatusCode,
		// 	})
		// 	return fmt.Errorf("%w: status %d for url %s", outgoingport.ErrUnexpectedStatus, fetchResp.StatusCode, targetURL)
		// }

	
		var data fetcher.KufarListings
		if err := json.Unmarshal(fetchResp.Body, &data); err != nil {
			logger.Error(ctx, "Failed to unmarshal Kufar JSON", err, nil)
			return fmt.Errorf("%w: unmarshal failed: %v", outgoingport.ErrDataUnprocessable, err)
		}

		
		if len(data.Ads) == 0 && len(data.RentalObjects) == 0 {
			logger.Debug(ctx, "Empty page reached, stopping pagination", outgoingport.Fields{"url": targetURL})
			break
		}

		shouldContinuePagination := true
		if fetchParams.IsBooking {
			for _, ad := range data.PolePosition {
				if ctx.Err() != nil { return ctx.Err() }

				listedAt, _ := time.Parse(time.RFC3339, ad.ListTime)
				linkInfo, err := valueobject.NewLinkInfo(listedAt, ad.AdId, true) 
				if err != nil {
					return fmt.Errorf("failed to create link info: %w", err)
				}

				// Вызываем handle, но ИГНОРИРУЕМ его ответ `continueProcessing`
				// Потому что старое VIP объявление не должно останавливать пагинацию!
				_, err = handle(linkInfo)
				if err != nil {
					return fmt.Errorf("handler failed on VIP ad %d: %w", ad.AdId, err)
				}
			}
		}

		var normalAds []fetcher.KufarAdItem
		if fetchParams.IsBooking {
			normalAds = data.RentalObjects
		} else {
			normalAds = data.Ads
		}

		for _, ad := range normalAds {
			if ctx.Err() != nil {
				return ctx.Err()
			}

			listedAt, parseErr := time.Parse(time.RFC3339, ad.ListTime)
			if parseErr != nil {
				logger.Warn(ctx, "Failed to parse date, skipping ad", outgoingport.Fields{
					"ad_id": ad.AdId,
					"error": parseErr.Error(),
				})
				continue
			}

			linkInfo, err := valueobject.NewLinkInfo(listedAt, ad.AdId, false)
			if err != nil {
				return fmt.Errorf("failed to create link info: %w", err)
			}

			continueProcessing, err := handle(linkInfo)
			if err != nil {
				return fmt.Errorf("handler failed on ad %d: %w", ad.AdId, err)
			}

			if !continueProcessing {
				shouldContinuePagination = false
				break
			}
		}

		if !shouldContinuePagination {
			logger.Debug(ctx, "Handler requested stop (time limit reached)", nil)
			break
		}

		if fetchParams.IsBooking {
			fetchParams.Page++
		} else {
			hasNextPage := false
			for _, pItem := range data.Pagination.Pages {
				if pItem.Label == "next" && pItem.Token != nil && *pItem.Token != "" {
					fetchParams.Cursor = *pItem.Token
					hasNextPage = true
					break
				}
			}

			if !hasNextPage {
				logger.Debug(ctx, "No 'next' token found, stopping pagination", nil)
				break
			}
		}
	}

	return nil
}
