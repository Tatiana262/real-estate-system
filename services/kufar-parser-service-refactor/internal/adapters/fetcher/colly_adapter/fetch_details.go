package collyadapter

import (
	"context"
	"fmt"
	"kufar-parser-service-refactor/internal/adapters/fetcher"
	"kufar-parser-service-refactor/internal/contextkeys"
	"kufar-parser-service-refactor/internal/domain/entity"
	"kufar-parser-service-refactor/internal/service/outgoingport"
	"net/http"
	"strconv"
	"time"

	"github.com/gocolly/colly/v2"
)

const nextDataScriptSelector = "script#__NEXT_DATA__"

func getURL(adId int64) string {
	return fmt.Sprintf("https://re.kufar.by/vi/%d", adId)
}

func (a *CollyFetcherAdapter) FetchDetails(ctx context.Context, adId int64) (*entity.RawListing, error) {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"adapter":     "CollyFetcherAdapter",
		"method":      "FetchDetails",
		"ad_id": 		adId,
	})

	collector := a.collector.Clone()

	var (
		toArchive   bool
		parserError error
		rawJson     string
	)

	url := getURL(adId)

	collector.OnHTML(nextDataScriptSelector, func(e *colly.HTMLElement) {
		if ctx.Err() != nil {
			parserError = ctx.Err()
			return
		}
		rawJson = e.Text
	})

	collector.OnError(func(r *colly.Response, err error) {
		if r.StatusCode == http.StatusNotFound || r.StatusCode == http.StatusGone {
			toArchive = true
			return
		}

		logger.Error(ctx, "Kufar API returned non-200 status", err, outgoingport.Fields{
			"url":    url,
			"status": r.StatusCode,
		})

		switch {
		case r.StatusCode >= http.StatusInternalServerError:
			parserError = fmt.Errorf("%w: remote server returned status %d for url %s", outgoingport.ErrFetchInfrastructureFailure, r.StatusCode, url)
		case r.StatusCode == http.StatusForbidden || r.StatusCode == http.StatusTooManyRequests || r.StatusCode == http.StatusLocked:
			parserError = fmt.Errorf("%w: blocked by kufar with status %d for url %s", outgoingport.ErrRateLimit, r.StatusCode, url)
		default:
			parserError = fmt.Errorf("%w: returned status %d for url %s", outgoingport.ErrUnexpectedStatus, r.StatusCode, url)
		}
		
	})

	
	
	visitErr := collector.Visit(url)
	collector.Wait() 

	if toArchive {
		lst, err := entity.NewRawArchivedListing(strconv.FormatInt(adId, 10), time.Now())
		if err != nil {
			return nil, fmt.Errorf("failed to create archived listing: %w", err)
		}
		return lst, nil
	}

	switch {
	case parserError != nil:
		return nil, parserError
	case visitErr != nil:
		return nil, fmt.Errorf("%w: colly network fetch failed: %v", outgoingport.ErrFetchInfrastructureFailure, visitErr)
	}

	if rawJson == "" {
		err := fmt.Errorf("%w: __NEXT_DATA__ JSON not found", outgoingport.ErrDataUnprocessable)
		logger.Error(ctx, "Could not find __NEXT_DATA__ JSON on the page", err, outgoingport.Fields{"url": url})	
		return nil, err
	}


	rec, err := fetcher.ToRawListing(ctx, rawJson, logger)
	if err != nil {
		logger.Error(ctx, "Failed to map response to domain record", err, nil)
		return nil, fmt.Errorf("mapping failed: %w", err)
	}
		
	return rec, nil
}
