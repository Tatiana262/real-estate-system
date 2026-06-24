package incomingport

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type PriceHistoryPoint struct {
	Day         time.Time `json:"day"`
	MinPriceUSD float64   `json:"price_usd"`
	MinPriceBYN float64   `json:"price_byn"`
}

type PriceHistoryResponse struct {
	MasterID uuid.UUID           `json:"master_id"`
	History  []PriceHistoryPoint `json:"history"`
}

type PriceHistoryProcessor interface {
	GetPriceHistory(ctx context.Context, masterID uuid.UUID) (*PriceHistoryResponse, error)
}
