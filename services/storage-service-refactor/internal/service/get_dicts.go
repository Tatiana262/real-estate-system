package service

import (
	"context"
	"fmt"
	"storage-service-refactor/internal/adapters/incomingport"
	"storage-service-refactor/internal/domain/valueobject"
	"storage-service-refactor/internal/service/outgoingport"

	"golang.org/x/sync/errgroup"
)

type GetDictsService struct {
	repo outgoingport.SearchRepository
}

func NewGetDictsService(repo outgoingport.SearchRepository) *GetDictsService {
	return &GetDictsService{repo: repo}
}

func (s *GetDictsService) GetCommonDictionaries(ctx context.Context) (*incomingport.CommonDictionariesResponse, error) {
	resp := &incomingport.CommonDictionariesResponse{}

	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() (err error) { resp.Categories, err = s.repo.GetDictCategories(ctx); return })
	g.Go(func() (err error) { resp.DealTypes, err = s.repo.GetDealTypes(ctx); return })
	g.Go(func() (err error) { resp.SellerTypes, err = s.repo.GetSellerTypes(ctx); return })
	g.Go(func() (err error) { resp.Regions, err = s.repo.GetDictRegions(ctx); return })

	if err := g.Wait(); err != nil {
		return nil, fmt.Errorf("failed to load dictionaries: %w", err)
	}

	return resp, nil
}

func (s *GetDictsService) GetCategoryDictionaries(ctx context.Context, category string) (*incomingport.CategoryDictionariesResponse, error) {
	resp := &incomingport.CategoryDictionariesResponse{}

	g, ctx := errgroup.WithContext(ctx)

	switch category {
	case valueobject.Apartment:
		g.Go(func() (err error) { resp.RepairTypes, err = s.repo.GetDictRepairTypes(ctx); return })
		g.Go(func() (err error) { resp.BathroomTypes, err = s.repo.GetDictBathroomTypes(ctx); return })
		g.Go(func() (err error) { resp.BalconyTypes, err = s.repo.GetDictBalconyTypes(ctx); return })
		g.Go(func() (err error) { resp.WallMaterials, err = s.repo.GetDictWallMaterials(ctx); return })

	case valueobject.House:
		g.Go(func() (err error) { resp.RepairTypes, err = s.repo.GetDictRepairTypes(ctx); return })
		g.Go(func() (err error) { resp.BathroomTypes, err = s.repo.GetDictBathroomTypes(ctx); return })
		g.Go(func() (err error) { resp.WallMaterials, err = s.repo.GetDictWallMaterials(ctx); return })

		g.Go(func() (err error) { resp.HouseTypes, err = s.repo.GetDictHouseTypes(ctx); return })
		g.Go(func() (err error) { resp.RoofMaterials, err = s.repo.GetDictRoofMaterials(ctx); return })
		g.Go(func() (err error) { resp.WaterTypes, err = s.repo.GetDictWaterTypes(ctx); return })
		g.Go(func() (err error) { resp.HeatingTypes, err = s.repo.GetDictHeatingTypes(ctx); return })
		g.Go(func() (err error) { resp.SewageTypes, err = s.repo.GetDictSewageTypes(ctx); return })
		g.Go(func() (err error) { resp.GasTypes, err = s.repo.GetDictGasTypes(ctx); return })
		g.Go(func() (err error) { resp.LandRights, err = s.repo.GetDictLandRights(ctx); return })

	case valueobject.Commercial:
		g.Go(func() (err error) { resp.RepairTypes, err = s.repo.GetDictRepairTypes(ctx); return })
		g.Go(func() (err error) { resp.CommercialTypes, err = s.repo.GetCommercialTypes(ctx); return })

	case valueobject.GarageAndParking:
		g.Go(func() (err error) { resp.GarageTypes, err = s.repo.GetGarageTypes(ctx); return })
		g.Go(func() (err error) { resp.ParkingTypes, err = s.repo.GetParkingTypes(ctx); return })
		g.Go(func() (err error) { resp.WallMaterials, err = s.repo.GetDictWallMaterials(ctx); return })
		g.Go(func() (err error) { resp.HeatingTypes, err = s.repo.GetDictHeatingTypes(ctx); return })

	case valueobject.Plot:
		g.Go(func() (err error) { resp.WaterTypes, err = s.repo.GetDictWaterTypes(ctx); return })
		g.Go(func() (err error) { resp.GasTypes, err = s.repo.GetDictGasTypes(ctx); return })
		g.Go(func() (err error) { resp.SewageTypes, err = s.repo.GetDictSewageTypes(ctx); return })
		g.Go(func() (err error) { resp.LandRights, err = s.repo.GetDictLandRights(ctx); return })

	case valueobject.Room:
		g.Go(func() (err error) { resp.RepairTypes, err = s.repo.GetDictRepairTypes(ctx); return })
		g.Go(func() (err error) { resp.BathroomTypes, err = s.repo.GetDictBathroomTypes(ctx); return })
		g.Go(func() (err error) { resp.BalconyTypes, err = s.repo.GetDictBalconyTypes(ctx); return })
		g.Go(func() (err error) { resp.WallMaterials, err = s.repo.GetDictWallMaterials(ctx); return })

	case valueobject.NewBuilding:
		g.Go(func() (err error) { resp.WallMaterials, err = s.repo.GetDictWallMaterials(ctx); return })

	case valueobject.Hotel:
		g.Go(func() (err error) { resp.HotelTypes, err = s.repo.GetHotelTypes(ctx); return })

	}
	
	if err := g.Wait(); err != nil {
		return nil, fmt.Errorf("failed to load dictionaries: %w", err)
	}

	return resp, nil
}

func (s *GetDictsService) GetLocationDictionaries(ctx context.Context, filters incomingport.LocationDictFilters) (*incomingport.LocationDictionariesResponse, error) {
	resp := &incomingport.LocationDictionariesResponse{}

	g, ctx := errgroup.WithContext(ctx)

	if filters.RegionSysName != nil && *filters.RegionSysName != "" {
		// Подгружаем Районы и Города для этой области
		g.Go(func() (err error) { 
			resp.Districts, err = s.repo.GetFilteredOSMValues(ctx, "osm_district", filters)
			return 
		})
		g.Go(func() (err error) { 
			resp.Localities, err = s.repo.GetFilteredOSMValues(ctx, "osm_locality", filters)
			return 
		})
	}

	if filters.District != nil && *filters.District != "" || filters.Locality != nil && *filters.Locality != "" {
		// Подгружаем Районы города и Микрорайоны ТОЛЬКО для этого города!
		g.Go(func() (err error) { 
			resp.Subdistricts, err = s.repo.GetFilteredOSMValues(ctx, "osm_subdistrict", filters)
			return 
		})
		g.Go(func() (err error) { 
			resp.Microdistricts, err = s.repo.GetFilteredOSMValues(ctx, "osm_microdistrict", filters)
			return 
		})
	}
	

	if err := g.Wait(); err != nil {
		return nil, fmt.Errorf("failed to load dictionaries: %w", err)
	}

	return resp, nil
}
