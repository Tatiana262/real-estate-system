package proxyadapter

import (
	"context"
	"encoding/json"
	"fmt"
	"realt-parser-service-refactor/internal/adapters/fetcher"
	"net/http"
	"realt-parser-service-refactor/internal/contextkeys"
	"realt-parser-service-refactor/internal/domain/valueobject"
	"realt-parser-service-refactor/internal/service/outgoingport"
	"time"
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

		
		requestBody := fetcher.BuildGraphQLRequestForLinks(fetchParams)

		jsonData, err := json.Marshal(requestBody)
		if err != nil {
			logger.Error(ctx, "Failed to marshal request variables", err, nil)
			return fmt.Errorf("%w: failed to marshal request variables: %v", outgoingport.ErrDataUnprocessable, err)
		}
		headers := map[string]string{"Content-Type": "application/json"}

		body, err := a.DoHTTP(ctx, fetcher.BaseURL, http.MethodPost, jsonData, headers)
		if err != nil {
			logger.Error(ctx, "Failed to fetch links", err, outgoingport.Fields{"parameters": string(jsonData)})
			return err 
		}

		var results []fetcher.AdItem
		var bookingData fetcher.ResponseRootForBooking
		var data fetcher.ResponseRoot
		if fetchParams.Category == fetcher.RealEstateRentForDayCategory {
			if err = json.Unmarshal(body, &bookingData); err == nil {
				results = bookingData.Data.SearchBookingObjects.Body.Results
			}
		} else {
			if err = json.Unmarshal(body, &data); err == nil {
				results = data.Data.SearchObjectsV2.Body.Results
			}
		}

		if err != nil {
			logger.Error(ctx, "Failed to unmarshal Realt JSON", err, nil)
			return fmt.Errorf("%w: unmarshal failed: %v", outgoingport.ErrDataUnprocessable, err)
		}
		
		if len(results) == 0  {
			logger.Debug(ctx, "Empty page reached, stopping pagination", outgoingport.Fields{"parameters": string(jsonData)})
			break
		}

		shouldContinuePagination := true
		for _, ad := range results {
			if ctx.Err() != nil {
				return ctx.Err()
			}

			url := fetcher.BuildAdURL(ad.Code, fetchParams)
			
			listedAt, _ := time.Parse(time.RFC3339, ad.UpdatedAt)
			linkInfo, err := valueobject.NewLinkInfo(listedAt, ad.Code, url)
			if err != nil {
				return fmt.Errorf("failed to create link info: %w", err)
			}

			
			continueProcessing, err := handle(linkInfo)
			if err != nil {
				return fmt.Errorf("handler failed on ad %d: %w", ad.Code, err)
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

		var totalCount int
		if fetchParams.Category == fetcher.RealEstateRentForDayCategory {
			totalCount = bookingData.Data.SearchBookingObjects.Body.Pagination.TotalCount
		} else {
			totalCount = data.Data.SearchObjectsV2.Body.Pagination.TotalCount
		}

		if fetchParams.Page * fetchParams.PageSize >= totalCount {
			logger.Debug(ctx, "Last page reached according to totalCount, stopping pagination", outgoingport.Fields{
				"page": fetchParams.Page,
				"total": totalCount,
			})
			break
		}

		fetchParams.Page++
		
	}

	return nil
}
