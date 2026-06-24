package fetcher

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"realt-parser-service-refactor/internal/contextkeys"
	"realt-parser-service-refactor/internal/domain/entity"
	"realt-parser-service-refactor/internal/service/outgoingport"
	"time"
)

// fetchDynamicPrice делает два запроса и возвращает цены BYN и USD
func FetchDynamicPrice(ctx context.Context, executor HTTPExecutor, adCode int64, listing *entity.RawListing) error {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"method":  "FetchDynamicPrice",
		"ad_id":   adCode,
	})

	// 1. Формируем даты (сегодня и +30 дней, чтобы найти свободное окно)
	now := time.Now()
	dateStart := now.Format("2006-01-02")
	dateEnd := now.AddDate(1, 6, 0).Format("2006-01-02")

	calendarRequest := BuildGraphQLRequestForCalendar(adCode, dateStart, dateEnd, CalendarQuery)
	jsonDataCalendar, err := json.Marshal(calendarRequest)
	if err != nil {
		return fmt.Errorf("%w: failed to marshal calendar variables: %v", outgoingport.ErrDataUnprocessable, err)
	}
	headers := map[string]string{"Content-Type": "application/json"}

	bodyCalendar, err := executor.DoHTTP(ctx, BaseURL, http.MethodPost, jsonDataCalendar, headers)
	if err != nil {
		logger.Error(ctx, "Failed to fetch calendar", err, outgoingport.Fields{"parameters": string(jsonDataCalendar)})
		return fmt.Errorf("executor failed to fetch calendar: %w", err)
	}

	var calResp GqlCalendarResponse
	if err := json.Unmarshal(bodyCalendar, &calResp); err != nil {
		logger.Error(ctx, "Failed to unmarshal calendar JSON", err, nil)
		return fmt.Errorf("%w: failed to decode calendar JSON: %v", outgoingport.ErrDataUnprocessable, err)
	}

	calUuid := calResp.Data.ObjectsCalendarGuestView.Uuid
	if calUuid == "" {
		return fmt.Errorf("%w: calendar uuid not found", outgoingport.ErrDataUnprocessable)
	}

	listing.RawData["security_deposit"] = calResp.Data.ObjectsCalendarGuestView.SecurityDeposit
	listing.RawData["check_in_time"] = calResp.Data.ObjectsCalendarGuestView.CheckInTime
	listing.RawData["check_out_time"] = calResp.Data.ObjectsCalendarGuestView.CheckOutTime
	listing.RawData["early_check_in"] = calResp.Data.ObjectsCalendarGuestView.EarlyCheckIn
	listing.RawData["late_check_out"] = calResp.Data.ObjectsCalendarGuestView.LateCheckOut

	// Ищем курс BYN (933) -> USD (840)
	var bynToUsdRate float64
	for _, r := range calResp.Data.ReferenceSearchCurrencyRates {
		if r.From == 933 && r.To == 840 {
			bynToUsdRate = r.Rate
			break
		}
	}

	for i := 0; ; i++ {
		fromDate := now.AddDate(0, 0, i).Format("2006-01-02")

		checkIn, checkOut, err := getAvailableDatesFrom(calResp.Data.ObjectsCalendarGuestView.Days, listing, fromDate)
		if err != nil {
			return err
		}

		priceRequest := BuildGraphQLRequestForPrice(calUuid, checkIn, checkOut, 1, PriceQuery)
		jsonDataPrice, err := json.Marshal(priceRequest)
		if err != nil {
			return fmt.Errorf("%w: failed to marshal price variables: %v", outgoingport.ErrDataUnprocessable, err)
		}

		bodyPrice, err := executor.DoHTTP(ctx, BaseURL, "POST", jsonDataPrice, headers)
		if err != nil {
			logger.Error(ctx, "Failed to fetch price", err, outgoingport.Fields{"parameters": string(jsonDataPrice)})
			return err
		}

		var priceResp GqlPriceResponse
		if err := json.Unmarshal(bodyPrice, &priceResp); err != nil {
			logger.Error(ctx, "Failed to unmarshal price JSON", err, nil)
			return fmt.Errorf("%w: failed to decode price JSON: %v", outgoingport.ErrDataUnprocessable, err)
		}
		if priceResp.Data == nil {
			continue
		}

		listing.RawData["price_byn"] = priceResp.Data.ObjectsCalendarCheckPeriod.TotalPrice
		listing.RawData["price_usd"] = math.Round(priceResp.Data.ObjectsCalendarCheckPeriod.TotalPrice * bynToUsdRate) // Переводим в доллары по их курсу
		return nil
	}

}

func getAvailableDatesFrom(days []Day, listing *entity.RawListing, fromDate string) (string, string, error) {
	// Ищем первый доступный день для брони
	var checkIn, checkOut string

	foundWindow := false
	for i := 0; i < len(days); i++ {

		if days[i].Date < fromDate {
			continue
		}

		if days[i].ToDayIsAvailableToBook && days[i].IsUnlocked {
			minDays := days[i].AvailableMinDays
			// Защита от странных данных из API: если вдруг придет 0, бронируем хотя бы на 1 ночь
			if minDays <= 0 {
				minDays = 1
			}

			if i+minDays >= len(days) {
				continue // Недостаточно дней в календаре для проверки этого окна
			}

			// Проверяем, что все дни внутри minDays разблокированы
			allDaysUnlocked := true
			for j := i; j < i+minDays; j++ {
				if !days[j].IsUnlocked {
					allDaysUnlocked = false
					break
				}
			}

			if allDaysUnlocked {
				// Окно найдено!
				checkIn = days[i].Date

				// parsedIn, err := time.Parse("2006-01-02", checkIn)
				// if err != nil {
				// 	continue // если формат даты сломался
				// }
				// checkOut = parsedIn.AddDate(0, 0, minDays).Format("2006-01-02")
				checkOut = days[i+minDays].Date

				listing.RawData["available_check_in_date"] = checkIn
				listing.RawData["available_check_out_date"] = checkOut
				listing.RawData["min_days_for_rent"] = minDays

				foundWindow = true
				break
			}

		}
	}
	if !foundWindow {
		return "", "", fmt.Errorf("%w: no available booking window found", outgoingport.ErrDataUnprocessable)
	} else {
		return checkIn, checkOut, nil
	}
}
