package fetcher


type KufarListings struct {
	Ads        []KufarAdItem `json:"ads"`
	Pagination kufarPages    `json:"pagination"`

	PolePosition	[]KufarAdItem `json:"pole_position"`
	RentalObjects	[]KufarAdItem `json:"rental_objects"`	
}

type KufarAdItem struct {
	AdId     int64  `json:"ad_id"`
	ListTime string `json:"list_time"`
}

type kufarPages struct {
	Pages []kufarPaginationItem `json:"pages"`
}

type kufarPaginationItem struct {
	Label string      `json:"label"`
	Token *string     `json:"token"`
}


