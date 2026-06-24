package collyadapter

import (
	"fmt"
	"time"

	"github.com/gocolly/colly/v2"
	"github.com/gocolly/colly/v2/extensions"
)

const fetcherTimeout = 15*time.Second

type CollyFetcherAdapter struct {
	collector *colly.Collector
}


func NewCollyFetcherAdapter() (*CollyFetcherAdapter, error) {
	c := colly.NewCollector(colly.AllowedDomains("api.kufar.by", "www.kufar.by", "re.kufar.by", "travel.kufar.by"), colly.AllowURLRevisit())

	c.SetRequestTimeout(fetcherTimeout)

	err := c.Limit(&colly.LimitRule{
		DomainGlob: "*kufar.by",
		Parallelism: 1,
		RandomDelay: 3 * time.Second,
	})
	if err != nil {
		return nil, fmt.Errorf("CollyFetcherAdapter: failed to set limit rule: %w", err)
	}

	extensions.RandomUserAgent(c) 
	extensions.Referer(c)      

	return &CollyFetcherAdapter{
		collector: c,
	}, nil
}
