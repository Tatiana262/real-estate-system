package proxyadapter

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"realt-parser-service-refactor/internal/adapters/fetcher"
	"realt-parser-service-refactor/internal/contextkeys"
	"realt-parser-service-refactor/internal/domain/entity"
	"realt-parser-service-refactor/internal/service/outgoingport"

	"github.com/PuerkitoBio/goquery"
)

const nextDataScriptSelector = "script#__NEXT_DATA__"

func (a *ProxyFetcherAdapter) FetchDetails(ctx context.Context, adURL string, adId int64) (*entity.RawListing, error) {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"adapter": "ProxyFetcherAdapter",
		"method":  "FetchDetails",
		"ad_url":  adURL,
	})

	body, err := a.DoHTTP(ctx, adURL, "GET", nil, nil)
	if err != nil {
		if errors.Is(err, outgoingport.ErrNotFound) {
			lst, archErr := entity.NewRawArchivedListing(strconv.FormatInt(adId, 10), time.Now())
			if archErr != nil {
				return nil, fmt.Errorf("failed to create archived listing: %w", archErr)
			}
			return lst, nil
		}

		return nil, err
	}

	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		// HTML не распарсился -> Фатальная (DLX)
		return nil, fmt.Errorf("%w: failed to parse HTML: %v", outgoingport.ErrDataUnprocessable, err)
	}

	rawJson := doc.Find(nextDataScriptSelector).First().Text()
	if rawJson == "" {
		logger.Warn(ctx, "Could not find __NEXT_DATA__ JSON on the page", nil)
		// Верстка сайта поменялась! Ретрай бессмысленен -> Фатальная (DLX)
		return nil, fmt.Errorf("%w: __NEXT_DATA__ JSON not found", outgoingport.ErrDataUnprocessable)
	}

	rec, err := fetcher.ToRawListing(ctx, rawJson, adURL, logger)
	if err != nil {
		logger.Error(ctx, "Failed to map response to domain record", err, nil)
		// Ошибка маппинга JSON в доменную сущность -> Фатальная (DLX)
		return nil, fmt.Errorf("mapping failed: %w", err)
	}

	if !hasAnyPrice(rec.RawData) {
		logger.Info(ctx, "Price missing in HTML, trying GraphQL fallback...", nil)

		if err := fetcher.FetchDynamicPrice(ctx, a, adId, rec); err != nil {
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
