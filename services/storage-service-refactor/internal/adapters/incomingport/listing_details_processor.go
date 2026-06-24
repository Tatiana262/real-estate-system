package incomingport

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type DetailedItem struct {
	MasterID         uuid.UUID       `json:"master_id"`
	Status           string          `json:"status"`
	Source           string          `json:"source"`
	AdLink           string          `json:"ad_link"`
	PriceUSD         float64         `json:"price_usd"`
	PriceBYN         float64         `json:"price_byn"`
	Currency         string          `json:"currency"` // Будет "" если в БД NULL
	PriceType 		 string           `json:"price_type"`
	ParsedAt         time.Time       `json:"parsed_at"`
	ArchivedAt       *time.Time      `json:"archived_at,omitempty"` // Скроется в JSON если nil
	Payload          json.RawMessage `json:"payload"`
}


type DuplicateItem struct {
	MasterID        uuid.UUID `json:"master_id"`
	Source          string    `json:"source"`   // Обязательное поле здесь
	AdLink          string    `json:"ad_link"`  // Обязательное поле здесь
	Status          string    `json:"status"`   
	PriceUSD        float64   `json:"price_usd"`
	PriceBYN        float64   `json:"price_byn"`
	PriceType 		 string           `json:"price_type"`
	Images          []string  `json:"images"`
	Address         string    `json:"address"`
	Title           string    `json:"title"`
	ParsedAt        time.Time `json:"parsed_at"`
}

type ListingDetails struct {
	MasterID   uuid.UUID    `json:"master_id"`
	BestItem   DetailedItem `json:"best_item"`
	Duplicates []DuplicateItem `json:"duplicates"`
}

type ListingDetailsProcessor interface {
	GetListingDetails(ctx context.Context, masterID uuid.UUID) (*ListingDetails, error)
}
