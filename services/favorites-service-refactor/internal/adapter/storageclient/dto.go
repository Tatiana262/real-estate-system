package storageclient

import (
	"time"

	"github.com/google/uuid"
)

type ListingCardsResponse struct {
	// MasterID uuid.UUID       `json:"master_id"`
	// Status   string          `json:"status"`
	// Payload  json.RawMessage `json:"payload"`

	MasterID        uuid.UUID `json:"master_id"`
	DuplicatesCount int       `json:"duplicates_count"`
	PriceUSD        float64   `json:"price_usd"`
	PriceBYN        float64   `json:"price_byn"`
	PriceType       string    `json:"price_type"`
	Images          []string  `json:"images"`
	Address         string    `json:"address"`
	Title           string    `json:"title"`
	ParsedAt        time.Time `json:"parsed_at"`

	Status string `json:"status"`
}

type GetListingsRequest struct {
	MasterIDs []uuid.UUID `json:"master_ids"`
}
