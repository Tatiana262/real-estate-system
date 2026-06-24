package service

import (
	"fmt"

	"storage-service-refactor/internal/adapters/incomingport"
	"storage-service-refactor/internal/domain/entity"
	"storage-service-refactor/internal/domain/valueobject"
)

func mapItemToDomain(item incomingport.UpsertBatchItem) (*entity.AdPublication, error) {
	gen := item.General
	if gen == nil {
		return nil, fmt.Errorf("general_dto is missing")
	}

	// 1. Создаем Value Objects (срабатывает бизнес-валидация!)
	adID, err := valueobject.NewAdID(gen.Source, gen.SourceAdID)
	if err != nil {
		return nil, err
	}

	priceType, err := valueobject.NewPriceType(gen.PriceType)
	if err != nil {
		return nil, err
	}

	price, err := valueobject.NewPriceInfo(gen.PriceUSD, gen.PriceBYN, gen.Currency, priceType)
	if err != nil {
		return nil, err
	}

	loc, err := valueobject.NewCoordinate(gen.Longitude, gen.Latitude)
	if err != nil {
		return nil, err
	}

	dealType, err := valueobject.NewDealType(gen.DealType)
	if err != nil {
		return nil, err
	}

	sellerType, err := valueobject.NewSellerType(gen.SellerType)
	if err != nil {
		return nil, err
	}

	category, err := valueobject.NewCategory(gen.Category)
	if err != nil {
		return nil, err
	}

	status, err := valueobject.NewStatus(gen.Status)
	if err != nil {
		return nil, err
	}

	// 2. Полиморфный маппинг специфичных атрибутов
	var attributes valueobject.CategoryAttributes

	switch spec := item.SpecificData.(type) {
	case incomingport.ApartmentDTO:
		attr, err := valueobject.NewApartmentAttributes(
			spec.Rooms, spec.Floor, spec.BuildingFloors, spec.YearBuilt,
			spec.AreaTotal, spec.AreaLiving, spec.AreaKitchen, spec.CeilingHeight,
			spec.IsNewBuild, spec.PricePerSquareMeter, spec.PriceTotalForMinDays,
			spec.RepairTypeKey, spec.BathroomTypeKey, spec.BalconyTypeKey, spec.WallMaterialKey,
		)
		if err != nil {
			return nil, fmt.Errorf("invalid apartment attributes: %w", err)
		}
		attributes = attr

	case incomingport.HouseDTO:
		attr, err := valueobject.NewHouseAttributes(spec.AreaTotal, spec.AreaLiving, spec.AreaKitchen,    
			spec.AreaPlot, spec.Rooms, spec.BuildingFloors, spec.YearBuilt, spec.CompletionPercent, spec.HasElectricity,
			spec.HasHotWater, spec.WallMaterialKey, spec.HouseTypeKey, spec.RoofMaterialKey, spec.WaterTypeKey,
			spec.HeatingTypeKey, spec.SewageTypeKey, spec.GasTypeKey, spec.LandRightsKey, spec.RepairTypeKey, spec.BathroomTypeKey)
			if err != nil {
				return nil, fmt.Errorf("invalid house attributes: %w", err)
			}
			attributes = attr

	case incomingport.CommercialDTO:
		attr, err := valueobject.NewCommercialAttributes(spec.AreaTotalMin, spec.AreaTotalMax, spec.Floor, spec.BuildingFloors,
			spec.RoomsMin, spec.RoomsMax, spec.ProvidesLegalAddress, spec.HasWater, spec.HasHeating, spec.HasElectricity, spec.HasSewage,
			spec.CommercialTypeKey, spec.RepairTypeKey)
			if err != nil {
				return nil, fmt.Errorf("invalid commercial attributes: %w", err)
			}
			attributes = attr

	case incomingport.GarageAndParkingDTO:
		attr, err := valueobject.NewGarageAttributes(spec.AreaTotalMin, spec.AreaTotalMax, spec.HasElectricity, spec.HasWater,
			spec.GarageTypeKey, spec.ParkingTypeKey, spec.WallMaterialKey, spec.HeatingTypeKey)
		if err != nil {
			return nil, fmt.Errorf("invalid garage_and_parking attributes: %w", err)
		}
		attributes = attr

	case incomingport.PlotDTO:
		attr, err := valueobject.NewPlotAttributes(spec.AreaPlot, spec.HasElectricity, spec.WaterTypeKey,
			spec.GasTypeKey, spec.SewageTypeKey, spec.LandRightsKey)
		if err != nil {
			return nil, fmt.Errorf("invalid plot attributes: %w", err)
		}
		attributes = attr

	case incomingport.RoomDTO:
		attr, err := valueobject.NewRoomAttributes(spec.AreaFlat, spec.AreaKitchen, spec.RoomsTotal, spec.AreaRoom,
			spec.RoomsOffered, spec.FlatShare, spec.Floor, spec.BuildingFloors, spec.YearBuilt, spec.IsNewBuild, 
			spec.HasFurniture, spec.RepairTypeKey, spec.BathroomTypeKey, spec.BalconyTypeKey, spec.WallMaterialKey)
		if err != nil {
			return nil, fmt.Errorf("invalid room attributes: %w", err)
		}
		attributes = attr
	
	case incomingport.NewBuildingDTO:
		attr, err := valueobject.NewNewBuildingAttributes(spec.DeveloperName, spec.IsCompleted, spec.DeadlineQuarter,
			spec.DeadlineYear, spec.FloorsMin, spec.FloorsMax, spec.IsShareParticipation, spec.WallMaterialKey)	
		if err != nil {
			return nil, fmt.Errorf("invalid new_building attributes: %w", err)
		}
		attributes = attr

	case incomingport.HotelDTO:
		attr, err := valueobject.NewHotelAttributes(spec.CheckInTime, spec.CheckOutTime, spec.RoomsCount, spec.MaxCapacity,
			spec.HasParking, spec.HasPool, spec.HasSauna, spec.HotelTypeKey)
		if err != nil {
			return nil, fmt.Errorf("invalid hotel attributes: %w", err)
		}
		attributes = attr

	case nil:
		attributes = nil 
	}

	// 3. Собираем всё в Сущность
	pub := entity.NewAdPublication(
		gen.ID, adID, status, category, dealType, price, loc, gen.SourceListedAt,
		gen.ParsedAt, gen.AdLink, sellerType, gen.SellerName,
		item.SemanticVector, attributes, gen.RawPayload, item.TaskID,
	)

	return pub, nil
}
