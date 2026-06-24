package outgoingport

import (
	"context"

	"storage-service-refactor/internal/adapters/incomingport"

	"github.com/google/uuid"
)

type SearchRepository interface {
	SearchListings(ctx context.Context, filters incomingport.SearchFilters) ([]incomingport.SearchItem, error)
	SearchCount(ctx context.Context, filters incomingport.SearchFilters) (uint64, error)

	GetPriceHistory(ctx context.Context, masterID uuid.UUID, interval string) ([]incomingport.PriceHistoryPoint, error)
	// GetClusterItems(ctx context.Context, masterID uuid.UUID) ([]incomingport.SearchItem, []incomingport.SearchItem, error)
	GetBestItemDetails(ctx context.Context, masterID uuid.UUID) (*incomingport.DetailedItem, error)
	GetDuplicateItems(ctx context.Context, masterID uuid.UUID) ([]incomingport.DuplicateItem, error)

	GetDictCategories(ctx context.Context) ([]incomingport.DictionaryItem, error)
	GetDictRegions(ctx context.Context) ([]incomingport.DictionaryItem, error) 

	GetDealTypes(ctx context.Context) ([]incomingport.DictionaryItem, error)
	GetSellerTypes(ctx context.Context) ([]incomingport.DictionaryItem, error)
	GetFilteredOSMValues(ctx context.Context, columnName string, filters incomingport.LocationDictFilters) ([]string, error)

	GetDictRepairTypes(ctx context.Context) ([]incomingport.DictionaryItem, error)
	GetDictBathroomTypes(ctx context.Context) ([]incomingport.DictionaryItem, error)
	GetDictBalconyTypes(ctx context.Context) ([]incomingport.DictionaryItem, error)
	GetDictWallMaterials(ctx context.Context) ([]incomingport.DictionaryItem, error)

	GetDictHouseTypes(ctx context.Context) ([]incomingport.DictionaryItem, error)
	GetDictRoofMaterials(ctx context.Context) ([]incomingport.DictionaryItem, error)
	GetDictWaterTypes(ctx context.Context) ([]incomingport.DictionaryItem, error)
	GetDictHeatingTypes(ctx context.Context) ([]incomingport.DictionaryItem, error)
	GetDictSewageTypes(ctx context.Context) ([]incomingport.DictionaryItem, error)
	GetDictGasTypes(ctx context.Context) ([]incomingport.DictionaryItem, error)
	GetDictLandRights(ctx context.Context) ([]incomingport.DictionaryItem, error)

	GetCommercialTypes(ctx context.Context) ([]incomingport.DictionaryItem, error)

	GetGarageTypes(ctx context.Context) ([]incomingport.DictionaryItem, error) 
	GetParkingTypes(ctx context.Context) ([]incomingport.DictionaryItem, error)

	GetHotelTypes(ctx context.Context) ([]incomingport.DictionaryItem, error)
}
