package fetcher

// Структуры для GraphQL запроса ссылок
type Sort struct {
	By    string `json:"by"`
	Order string `json:"order"`
}
type Pagination struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
}
type AddressV2 struct {
	RegionUuid string `json:"stateRegionUuid,omitempty"`
	TownUuid   string `json:"townUuid,omitempty"`
}

type Where struct {
	AddressList    []AddressV2 `json:"addressV2"`
	Category       int         `json:"category"`
	ObjectType     []int       `json:"objectType,omitempty"`
	BookingType    []int       `json:"bookingObjects,omitempty"`
}

type Data struct {
	Where      Where      `json:"where"`
	Pagination Pagination `json:"pagination"`
	Sort       []Sort     `json:"sort"`
}
type RequestVariables struct {
	Data Data `json:"data"`
}

type GraphQLRequest struct {
	Query     string           `json:"query"`
	Variables RequestVariables `json:"variables"`
}

func BuildGraphQLRequestForLinks(params FetchParams) *GraphQLRequest {

	variables := RequestVariables{
		Data: Data{
			Where: Where{
				AddressList:    []AddressV2{
					{
						RegionUuid: params.RegionUuid,
						TownUuid: params.TownUuid,
					},
				}, 
				Category:       params.Category,
				ObjectType:     params.ObjectType,
			},
			Pagination: Pagination{Page: params.Page, PageSize: PageSize},
			Sort:       []Sort{{By: SortBy, Order: SortOrder}},
		},
	}

	if params.BookingType != 0 {
		variables.Data.Where.BookingType = []int{params.BookingType}
	}

	if params.Category == RealEstateRentForDayCategory {
		return &GraphQLRequest{
			Query: BookingLinksQuery,
			Variables: variables,
		}
	} 
		
	return &GraphQLRequest{
		Query: LinksQuery,
		Variables: variables,
	}

}


// Структуры для GraphQL запроса календаря
type CalendarAndRatesData struct {
	Code      int64  `json:"code"`
	DateStart string `json:"dateStart"`
	DateEnd   string `json:"dateEnd"`
}
type CalendarAndRatesVariables struct {
	Data CalendarAndRatesData `json:"data"`
}

type CalendarAndRatesRequest struct {
	Query     string                    `json:"query"`
	Variables CalendarAndRatesVariables `json:"variables"`
}

func BuildGraphQLRequestForCalendar(adCode int64, dateStart string, dateEnd string, query string) *CalendarAndRatesRequest {
	return &CalendarAndRatesRequest{
		Query: query,
		Variables: CalendarAndRatesVariables{
			Data: CalendarAndRatesData{
				Code:      adCode,
				DateStart: dateStart,
				DateEnd:   dateEnd,
			},
		},
	}
}


// Структуры для GraphQL запроса цены
type PriceData struct {
	DateStart string `json:"startDate"`
	DateEnd   string `json:"endDate"`

	CountAdult int8 `json:"countAdult"`
	CountPets  int8 `json:"countPets"`
	CountTeen  int8 `json:"countTeen"`
	CountKid   int8 `json:"countKid"`
	CountBaby  int8 `json:"countBaby"`
}

type PriceVariables struct {
	CalendarUuid string       `json:"calendarUuid"`
	Data         PriceData `json:"data"`
}

type PriceRequest struct {
	Query     string            `json:"query"`
	Variables PriceVariables `json:"variables"`
}

func BuildGraphQLRequestForPrice(calUuid string, dateStart string, dateEnd string, countAdult int8, query string) *PriceRequest {
	return &PriceRequest{
		Query: query,
		Variables: PriceVariables{
			CalendarUuid: calUuid,
			Data: PriceData{
				DateStart:  dateStart,
				DateEnd:    dateEnd,
				CountAdult: countAdult,
			},
		},
	}
}
