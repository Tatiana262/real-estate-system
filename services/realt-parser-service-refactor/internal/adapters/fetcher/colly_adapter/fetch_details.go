package collyadapter

import (
	"context"
	"fmt"
	"net/http"
	"realt-parser-service-refactor/internal/adapters/fetcher"
	"realt-parser-service-refactor/internal/contextkeys"
	"realt-parser-service-refactor/internal/domain/entity"
	"realt-parser-service-refactor/internal/service/outgoingport"
	"strconv"
	"time"

	"github.com/gocolly/colly/v2"
)

const nextDataScriptSelector = "script#__NEXT_DATA__"

func (a *CollyFetcherAdapter) FetchDetails(ctx context.Context, adURL string, adID int64) (*entity.RawListing, error) {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"adapter": "CollyFetcherAdapter",
		"method":  "FetchDetails",
		"ad_id":   adID,
	})

	collector := a.collector.Clone()

	var (
		toArchive   bool
		parserError error
		rawJson     string
	)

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

		logger.Error(ctx, "Failed to fetch ad details", err, outgoingport.Fields{
			"ad_url": adURL,
			"status": r.StatusCode,
		})
		
		switch {
		case r.StatusCode >= http.StatusInternalServerError:
			parserError = fmt.Errorf("%w: remote server returned status %d for url %s", outgoingport.ErrFetchInfrastructureFailure, r.StatusCode, adURL)
		case r.StatusCode == http.StatusForbidden || r.StatusCode == http.StatusTooManyRequests || r.StatusCode == http.StatusLocked:
			parserError = fmt.Errorf("%w: blocked by realt with status %d for url %s", outgoingport.ErrRateLimit, r.StatusCode, adURL)
		default:
			parserError = fmt.Errorf("%w: returned status %d for url %s", outgoingport.ErrUnexpectedStatus, r.StatusCode, adURL)
		}

	})


	visitErr := collector.Visit(adURL)
	collector.Wait()

	if toArchive {
		lst, err := entity.NewRawArchivedListing(strconv.FormatInt(adID, 10), time.Now())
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
		logger.Error(ctx, "Could not find __NEXT_DATA__ JSON on the page", err, outgoingport.Fields{"url": adURL})	
		return nil, err
	}

	
	rec, err := fetcher.ToRawListing(ctx, rawJson, adURL, logger)
	if err != nil {
		logger.Error(ctx, "Failed to map response to domain record", err, nil)
		return nil, fmt.Errorf("mapping failed: %w", err)
	}

	if !hasAnyPrice(rec.RawData) {
		logger.Info(ctx, "Price missing in HTML, trying GraphQL fallback...", nil)

		if err := fetcher.FetchDynamicPrice(ctx, a, adID, rec); err != nil {
			logger.Error(ctx, "Failed to get dynamic price", err, nil)
		}
	}

	return rec, nil
}

// Вспомогательная функция для проверки наличия цены в карте RawData
func hasAnyPrice(data map[string]interface{}) bool {
	keys := []string{
		"price_byn", "price_min_byn", "price_max_byn",
		"price_per_M2_byn", "price_per_M2_max_byn",
		"price_per_person_byn", "price_ex_byn", "price_per_M2_ex_byn",
	}
	for _, k := range keys {
		if _, ok := data[k]; ok {
			return true
		}
	}
	return false
}