package collyadapter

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

	"github.com/gocolly/colly/v2"
)

func (a *CollyFetcherAdapter) FetchSingleSourceLinks(
	ctx context.Context,
	category valueobject.Category,
	location valueobject.Location,
	sourceType valueobject.SourceType,
	handle outgoingport.FetchHandler,
) error {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"adapter":     "CollyFetcherAdapter",
		"method":      "FetchSingleSourceLinks",
		"source_type": sourceType,
	})

	fetchParams, err := fetcher.GetParamsForSingleSource(category, location, sourceType)
	if err != nil {
		logger.Error(ctx, "Error while getting fetch params", err, nil)
		return err
	}

	var (
		processErr               error
		shouldContinuePagination = true
	)

	c := a.collector.Clone()

	c.OnResponse(func(r *colly.Response) {
		if ctx.Err() != nil {
			processErr = ctx.Err()
			return
		}

		if r.StatusCode != http.StatusOK {
			processErr = fmt.Errorf("%w: returned status %d for url %s", outgoingport.ErrUnexpectedStatus, r.StatusCode, r.Request.URL.String())
			return
		}

		var data fetcher.KufarListings
		if err := json.Unmarshal(r.Body, &data); err != nil {
			logger.Error(ctx, "Failed to unmarshal Kufar JSON", err, nil)
			processErr = fmt.Errorf("%w: unmarshal failed: %v", outgoingport.ErrDataUnprocessable, err)
			return
		}

		if len(data.Ads) == 0 && len(data.RentalObjects) == 0 {
			logger.Debug(ctx, "Empty page reached, stopping pagination", outgoingport.Fields{"url": r.Request.URL.String()})
			shouldContinuePagination = false
			return
		}

		if fetchParams.IsBooking {
			for _, ad := range data.PolePosition {
				if ctx.Err() != nil {
					processErr = ctx.Err()
					return
				}

				listedAt, _ := time.Parse(time.RFC3339, ad.ListTime)
				linkInfo, err := valueobject.NewLinkInfo(listedAt, ad.AdId, true)
				if err != nil {
					processErr = fmt.Errorf("failed to create link info: %w", err)
					return
				}

				// Вызываем handle, но ИГНОРИРУЕМ его ответ `continueProcessing`
				// Потому что старое VIP объявление не должно останавливать пагинацию!
				_, err = handle(linkInfo)
				if err != nil {
					processErr = fmt.Errorf("handler failed on ad %d: %w", ad.AdId, err)
					shouldContinuePagination = false
					return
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
				processErr = ctx.Err()
				return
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
				processErr = fmt.Errorf("failed to create link info: %w", err)
				return
			}

			continueProcessing, err := handle(linkInfo)
			if err != nil {
				processErr = fmt.Errorf("handler failed on ad %d: %w", ad.AdId, err)
				shouldContinuePagination = false
				return
			}

			if !continueProcessing {
				shouldContinuePagination = false
				break
			}
		}

		if shouldContinuePagination {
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
					shouldContinuePagination = false
				}
			}

			if shouldContinuePagination {
				nextURL, _ := fetcher.BuildURLFromParams(fetchParams)

				if err := r.Request.Visit(nextURL); err != nil {
					processErr = fmt.Errorf("%w: failed to visit next page %s: %v", outgoingport.ErrFetchInfrastructureFailure, nextURL, err)
					r.Request.Abort() 
					return
				}
			}
		}
	})

	c.OnError(func(r *colly.Response, err error) {
		logger.Error(ctx, "Kufar API returned non-200 status", err, outgoingport.Fields{
			"url":    r.Request.URL.String(),
			"status": r.StatusCode,
		})

		switch {
		case r.StatusCode >= http.StatusInternalServerError:
			processErr = fmt.Errorf("%w: remote server returned status %d for url %s", outgoingport.ErrFetchInfrastructureFailure, r.StatusCode, r.Request.URL.String())
		case r.StatusCode == http.StatusForbidden || r.StatusCode == http.StatusTooManyRequests || r.StatusCode == http.StatusLocked:
			processErr = fmt.Errorf("%w: blocked by kufar with status %d for url %s", outgoingport.ErrRateLimit, r.StatusCode, r.Request.URL.String())
		default:
			processErr = fmt.Errorf("%w: returned status %d for url %s", outgoingport.ErrUnexpectedStatus, r.StatusCode, r.Request.URL.String())
		}
	})

	initialURL, _ := fetcher.BuildURLFromParams(fetchParams)
	visitErr := c.Visit(initialURL)
	c.Wait()

	switch {
	case processErr != nil:
		return processErr

	case visitErr != nil:
		return fmt.Errorf("%w: colly network fetch failed: %v", outgoingport.ErrFetchInfrastructureFailure, visitErr)
	}

	return nil
}
