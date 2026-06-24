package fetcher

// Структуры для парсинга ответа от Realt.by
type ResponseRoot struct {
	Data struct {
		SearchObjectsV2 struct {
			Body ListingBody `json:"body"`
		} `json:"searchObjectsV2"`
	} `json:"data"`
}

type ResponseRootForBooking struct {
	Data struct {
		SearchBookingObjects struct {
			Body ListingBody `json:"body"`
		} `json:"searchBookingObjects"`
	} `json:"data"`
}

type ListingBody struct {
	Results    []AdItem       `json:"results"`
	Pagination PaginationItem `json:"pagination"`
}
type AdItem struct {
	Code      int64  `json:"code"`
	UpdatedAt string `json:"updatedAt"`
}
type PaginationItem struct {
	Page       int `json:"page"`
	PageSize   int `json:"pageSize"`
	TotalCount int `json:"totalCount"`
}


// Структуры для парсинга ответов по календарю и цене
type GqlCalendarResponse struct {
	Data struct {
		ObjectsCalendarGuestView struct {
			Uuid            string  `json:"uuid"`
			SecurityDeposit float64 `json:"securityDeposit"`
			CheckInTime     string  `json:"checkInTime"`
			CheckOutTime    string  `json:"checkOutTime"`
			EarlyCheckIn    bool    `json:"earlyCheckIn"`
			LateCheckOut    bool    `json:"lateCheckOut"`
			Days            []Day   `json:"days"`
		} `json:"objectsCalendarGuestView"`
		ReferenceSearchCurrencyRates []struct {
			From int     `json:"from"`
			To   int     `json:"to"`
			Rate float64 `json:"rate"`
		} `json:"referenceSearchCurrencyRates"`
	} `json:"data"`
}

type Day struct {
	Date                   string `json:"date"`
	ToDayIsAvailableToBook bool   `json:"toDayIsAvailableToBook"`
	IsUnlocked             bool   `json:"isUnlocked"`
	AvailableMinDays       int    `json:"availableMinDays"`
}

type GqlPriceResponse struct {
	Data *struct {
		ObjectsCalendarCheckPeriod struct {
			TotalPrice float64 `json:"totalPrice"`
		} `json:"objectsCalendarCheckPeriod"`
	} `json:"data"`
}
