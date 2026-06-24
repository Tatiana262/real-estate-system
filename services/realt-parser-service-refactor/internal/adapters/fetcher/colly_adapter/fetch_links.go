package collyadapter

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"realt-parser-service-refactor/internal/adapters/fetcher"
	"realt-parser-service-refactor/internal/contextkeys"
	"realt-parser-service-refactor/internal/domain/valueobject"
	"realt-parser-service-refactor/internal/service/outgoingport"
	"time"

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

	c.OnRequest(func(r *colly.Request) {
		logger.Debug(ctx, "Making request to fetch links", outgoingport.Fields{
			"url": r.URL.String(),
		})

		r.Headers.Set("Content-Type", "application/json")
		r.Headers.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/119.0.0.0 Safari/537.36")
	})

	c.OnResponse(func(r *colly.Response) {
		if ctx.Err() != nil {
			processErr = ctx.Err()
			return
		}

		if r.StatusCode != http.StatusOK {
			processErr = fmt.Errorf("%w: returned status %d for url %s", outgoingport.ErrUnexpectedStatus, r.StatusCode, r.Request.URL.String())
			return
		}

		var results []fetcher.AdItem

		if fetchParams.Category == fetcher.RealEstateRentForDayCategory {
			var bookingData fetcher.ResponseRootForBooking
			if err = json.Unmarshal(r.Body, &bookingData); err == nil {
				results = bookingData.Data.SearchBookingObjects.Body.Results
			}
		} else {
			var data fetcher.ResponseRoot
			if err = json.Unmarshal(r.Body, &data); err == nil {
				results = data.Data.SearchObjectsV2.Body.Results
			}
		}

		if err != nil {
			logger.Error(ctx, "Failed to unmarshal Realt JSON", err, nil)
			processErr = fmt.Errorf("%w: unmarshal failed: %v", outgoingport.ErrDataUnprocessable, err)
			return 
		}
		
		if len(results) == 0  {
			logger.Debug(ctx, "Empty page reached, stopping pagination", nil)
			shouldContinuePagination = false
			return
		}


		for _, ad := range results {
			if ctx.Err() != nil {
				processErr = ctx.Err()
				return
			}

			// тут формируется url
			url := fetcher.BuildAdURL(ad.Code, fetchParams)
			
			listedAt, _ := time.Parse(time.RFC3339, ad.UpdatedAt)
			linkInfo, err := valueobject.NewLinkInfo(listedAt, ad.Code, url)
			if err != nil {
				processErr = fmt.Errorf("failed to create link info: %w", err)
			}

			continueProcessing, err := handle(linkInfo)
			if err != nil {
				processErr = fmt.Errorf("handler failed on ad %d: %w", ad.Code, err)
				shouldContinuePagination = false
				return
			}

			if !continueProcessing {
				shouldContinuePagination = false
				break
			}
		}

		if shouldContinuePagination {
			fetchParams.Page++

			req := fetcher.BuildGraphQLRequestForLinks(fetchParams)
			jsonData, err := json.Marshal(req)
			if err != nil {
				processErr = fmt.Errorf("realt adapter: failed to marshal variables: %w", err)
				return 
			}

			if err := r.Request.PostRaw(fetcher.BaseURL, jsonData); err != nil {
				processErr = fmt.Errorf("%w: failed to post next page: %v", outgoingport.ErrFetchInfrastructureFailure, err)
				r.Request.Abort() 
				return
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
			processErr = fmt.Errorf("%w: blocked by realt with status %d for url %s", outgoingport.ErrRateLimit, r.StatusCode, r.Request.URL.String())
		default:
			processErr = fmt.Errorf("%w: returned status %d for url %s", outgoingport.ErrUnexpectedStatus, r.StatusCode, r.Request.URL.String())
		}
		
	})

	req := fetcher.BuildGraphQLRequestForLinks(fetchParams)
	jsonData, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("realt adapter: failed to marshal variables: %w", err)
	}
	visitErr := c.PostRaw(fetcher.BaseURL, jsonData)
	c.Wait() 

	switch {
	case processErr != nil:
		return processErr

	case visitErr != nil:
		return fmt.Errorf("%w: colly network fetch failed: %v", outgoingport.ErrFetchInfrastructureFailure, visitErr)
	}	

	return nil
}