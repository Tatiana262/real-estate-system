package entity

import (
	"time"

	"github.com/google/uuid"
)

type ListingCard struct {
	MasterID        uuid.UUID 
	DuplicatesCount int       
	PriceUSD        float64   
	PriceBYN        float64
	PriceType       string  
	Images          []string  
	Address         string    
	Title           string    
	ParsedAt        time.Time 

	Status string 
}

type ListingCardsPage struct {
	Objects      []ListingCard
	TotalCount   int64
	CurrentPage  int
	ItemsPerPage int
}
