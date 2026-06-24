package rest

import (
	"encoding/json"
	"fmt"
	"net/http"

	"storage-service-refactor/internal/adapters/incomingport"
	"storage-service-refactor/internal/domain/valueobject"

	"github.com/go-playground/validator/v10"
)

type SearchListingsHandler struct {
	service   incomingport.SearchProcessor
	validator *validator.Validate
}

func NewSearchListingsHandler(svc incomingport.SearchProcessor) *SearchListingsHandler {
	return &SearchListingsHandler{
		service:   svc,
		validator: validator.New(validator.WithRequiredStructEnabled()),
	}
}

func (h *SearchListingsHandler) buildSearchFilters(req SearchRequest) (*incomingport.SearchFilters, error) {
	if err := h.validator.Struct(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	filters := &incomingport.SearchFilters{
		Category: req.Category,
		DealType: req.DealType,

		MinPriceBYN: req.MinPriceBYN,
		MaxPriceBYN: req.MaxPriceBYN,
		MinPriceUSD: req.MinPriceUSD,
		MaxPriceUSD: req.MaxPriceUSD,
		// IsPerSquareMeter: req.IsPerSquareMeter,

		Region:        req.Region,
		District:      req.District,
		Locality:      req.Locality,
		Subdistrict:   req.Subdistrict,
		Microdistrict: req.Microdistrict,

		SellerType: req.SellerType,

		SearchQuery: req.SearchQuery,

		Limit:  req.Limit,
		Offset: req.Offset,
		SortBy: req.SortBy,
	}

	if len(req.CategorySpecificFilters) > 0 && string(req.CategorySpecificFilters) != "null" {
		switch req.Category {
		case valueobject.Apartment:
			var aptFilters ApartmentFilters
			if err := json.Unmarshal(req.CategorySpecificFilters, &aptFilters); err != nil {
				return nil, fmt.Errorf("invalid apartment filters json: %w", err)
			}

			if err := h.validator.Struct(aptFilters); err != nil {
				return nil, fmt.Errorf("apartment filters validation failed: %w", err)
			}

			filters.CategorySpecific = incomingport.ApartmentFilters{
				Rooms:             aptFilters.Rooms,
				FloorMin:          aptFilters.FloorMin,
				FloorMax:          aptFilters.FloorMax,
				BuildingFloorsMin: aptFilters.BuildingFloorsMin,
				BuildingFloorsMax: aptFilters.BuildingFloorsMax,
				YearBuiltMin:      aptFilters.YearBuiltMin,
				YearBuiltMax:      aptFilters.YearBuiltMax,

				AreaTotalMin:   aptFilters.AreaTotalMin,
				AreaTotalMax:   aptFilters.AreaTotalMax,
				AreaLivingMin:  aptFilters.AreaLivingMin,
				AreaLivingMax:  aptFilters.AreaLivingMax,
				AreaKitchenMin: aptFilters.AreaKitchenMin,
				AreaKitchenMax: aptFilters.AreaKitchenMax,

				CeilingHeightMin: aptFilters.CeilingHeightMin,
				CeilingHeightMax: aptFilters.CeilingHeightMax,

				IsNewBuild: aptFilters.IsNewBuild,

				MinPricePerM2USD:            aptFilters.MinPricePerM2USD,
				MaxPricePerM2USD:            aptFilters.MaxPricePerM2USD,
				MinPriceForAvailableMinDays: aptFilters.PriceForAvailableMinDaysMin,
				MaxPriceForAvailableMinDays: aptFilters.PriceForAvailableMinDaysMax,

				RepairTypes:   aptFilters.RepairTypes,
				BathroomTypes: aptFilters.BathroomTypes,
				BalconyTypes:  aptFilters.BalconyTypes,
				WallMaterials: aptFilters.WallMaterials,
			}

		case valueobject.House:
			var houseFilters HouseFilters 
			
			if err := json.Unmarshal(req.CategorySpecificFilters, &houseFilters); err != nil {
				return nil, fmt.Errorf("invalid house filters json: %w", err)
			}
			if err := h.validator.Struct(houseFilters); err != nil {
				return nil, fmt.Errorf("house filters validation failed: %w", err)
			}

			// Маппим проверенные данные в "чистую" структуру порта
			filters.CategorySpecific = incomingport.HouseFilters{
				// Площади
				AreaTotalMin:   houseFilters.AreaTotalMin,
				AreaTotalMax:   houseFilters.AreaTotalMax,
				AreaLivingMin:  houseFilters.AreaLivingMin,
				AreaLivingMax:  houseFilters.AreaLivingMax,
				AreaKitchenMin: houseFilters.AreaKitchenMin,
				AreaKitchenMax: houseFilters.AreaKitchenMax,
				AreaPlotMin:    houseFilters.AreaPlotMin,
				AreaPlotMax:    houseFilters.AreaPlotMax,

				// Числовые параметры здания
				Rooms:                houseFilters.Rooms,
				BuildingFloorsMin:    houseFilters.BuildingFloorsMin,
				BuildingFloorsMax:    houseFilters.BuildingFloorsMax,
				YearBuiltMin:         houseFilters.YearBuiltMin,
				YearBuiltMax:         houseFilters.YearBuiltMax,
				CompletionPercentMin: houseFilters.CompletionPercentMin,
				CompletionPercentMax: houseFilters.CompletionPercentMax,

				// Булевы параметры
				HasElectricity: houseFilters.HasElectricity,
				HasHotWater:    houseFilters.HasHotWater,

				// Справочники
				HouseTypes:    houseFilters.HouseTypes,
				WallMaterials: houseFilters.WallMaterials,
				RoofMaterials: houseFilters.RoofMaterials,
				WaterTypes:    houseFilters.WaterTypes,
				HeatingTypes:  houseFilters.HeatingTypes,
				SewageTypes:   houseFilters.SewageTypes,
				GasTypes:      houseFilters.GasTypes,
				LandRights:    houseFilters.LandRights,
				RepairTypes:   houseFilters.RepairTypes,
				BathroomTypes: houseFilters.BathroomTypes,
			}

		case valueobject.Commercial:
			var commFilters CommercialFilters 
			
			if err := json.Unmarshal(req.CategorySpecificFilters, &commFilters); err != nil {
				return nil, fmt.Errorf("invalid commercial filters json: %w", err)
			}
			if err := h.validator.Struct(commFilters); err != nil {
				return nil, fmt.Errorf("commercial filters validation failed: %w", err)
			}

			filters.CategorySpecific = incomingport.CommercialFilters{
				AreaTotalMin:         commFilters.AreaTotalMin,
				AreaTotalMax:         commFilters.AreaTotalMax,
				FloorMin:             commFilters.FloorMin,
				FloorMax:             commFilters.FloorMax,
				RoomsMin:             commFilters.RoomsMin,
				RoomsMax:             commFilters.RoomsMax,
				ProvidesLegalAddress: commFilters.ProvidesLegalAddress,
				HasWater:             commFilters.HasWater,
				HasHeating:           commFilters.HasHeating,
				HasElectricity:       commFilters.HasElectricity,
				HasSewage:            commFilters.HasSewage,
				CommercialTypes:      commFilters.CommercialTypes,
				RepairTypes:          commFilters.RepairTypes,
			}

		case valueobject.GarageAndParking:
			var gpFilters GarageFilters 
			
			if err := json.Unmarshal(req.CategorySpecificFilters, &gpFilters); err != nil {
				return nil, fmt.Errorf("invalid garage_and_parking filters json: %w", err)
			}
			if err := h.validator.Struct(gpFilters); err != nil {
				return nil, fmt.Errorf("garage_and_parking filters validation failed: %w", err)
			}

			filters.CategorySpecific = incomingport.GarageFilters{
				AreaTotalMin:   gpFilters.AreaTotalMin,
				AreaTotalMax:   gpFilters.AreaTotalMax,
				HasElectricity: gpFilters.HasElectricity,
				HasWater:       gpFilters.HasWater,
				GarageTypes:    gpFilters.GarageTypes,
				ParkingTypes:   gpFilters.ParkingTypes,
				HeatingTypes:   gpFilters.HeatingTypes,
			}

		case valueobject.Plot:
			var plFilters PlotFilters

			if err := json.Unmarshal(req.CategorySpecificFilters, &plFilters); err != nil {
				return nil, fmt.Errorf("invalid plot filters json: %w", err)
			}
			if err := h.validator.Struct(plFilters); err != nil {
				return nil, fmt.Errorf("plot filters validation failed: %w", err)
			}

			filters.CategorySpecific = incomingport.PlotFilters{
				AreaPlotMin: plFilters.AreaPlotMin,
				AreaPlotMax: plFilters.AreaPlotMax,
				HasElectricity: plFilters.HasElectricity,
				WaterTypes: plFilters.WaterTypes,
				GasTypes: plFilters.GasTypes,
				SewageTypes: plFilters.SewageTypes,
				LandRights: plFilters.LandRights,
			}

		case valueobject.Room:
			var rmFilters RoomFilters

			if err := json.Unmarshal(req.CategorySpecificFilters, &rmFilters); err != nil {
				return nil, fmt.Errorf("invalid room filters json: %w", err)
			}
			if err := h.validator.Struct(rmFilters); err != nil {
				return nil, fmt.Errorf("room filters validation failed: %w", err)
			}

			filters.CategorySpecific = incomingport.RoomFilters{
				AreaRoomMin: rmFilters.AreaRoomMin,
				AreaRoomMax: rmFilters.AreaRoomMax,
				RoomsOffered: rmFilters.RoomsOffered,
				RoomsTotal: rmFilters.RoomsTotal,
				FloorMin: rmFilters.FloorMin,
				FloorMax: rmFilters.FloorMax,
				BuildingFloorsMin: rmFilters.BuildingFloorsMin,
				BuildingFloorsMax: rmFilters.BuildingFloorsMax,
				YearBuiltMin: rmFilters.YearBuiltMin,
				YearBuiltMax: rmFilters.YearBuiltMax,
				HasFurniture: rmFilters.HasFurniture,
				RepairTypes: rmFilters.RepairTypes,
				BathroomTypes: rmFilters.BathroomTypes,
				BalconyTypes: rmFilters.BalconyTypes,
				WallMaterials: rmFilters.WallMaterials,
			}

		case valueobject.NewBuilding:
			var nbFilters NewBuildingFilters

			if err := json.Unmarshal(req.CategorySpecificFilters, &nbFilters); err != nil {
				return nil, fmt.Errorf("invalid new_building filters json: %w", err)
			}
			if err := h.validator.Struct(nbFilters); err != nil {
				return nil, fmt.Errorf("new_building filters validation failed: %w", err)
			}

			filters.CategorySpecific = incomingport.NewBuildingFilters{
				DeveloperName: nbFilters.DeveloperName,
				IsCompleted: nbFilters.IsCompleted,
				DeadlineYearMin: nbFilters.DeadlineYearMin,
				DeadlineYearMax: nbFilters.DeadlineYearMax,
				IsShareParticipation: nbFilters.IsShareParticipation,
				WallMaterials: nbFilters.WallMaterials,
			}


		case valueobject.Hotel:
			var htlFilters HotelFilters

			if err := json.Unmarshal(req.CategorySpecificFilters, &htlFilters); err != nil {
				return nil, fmt.Errorf("invalid hotel filters json: %w", err)
			}
			if err := h.validator.Struct(htlFilters); err != nil {
				return nil, fmt.Errorf("hotel filters validation failed: %w", err)
			}

			filters.CategorySpecific = incomingport.HotelFilters{
				RoomsCountMin: htlFilters.RoomsCountMin,
				RoomsCountMax: htlFilters.RoomsCountMax,
				MaxCapacity: htlFilters.MaxCapacity,
				HasParking: htlFilters.HasParking,
				HasPool: htlFilters.HasPool,
				HasSauna: htlFilters.HasSauna,
				HotelTypes: htlFilters.HotelTypes,
			}

		}

		
	}

	return filters, nil
}

// POST /listings/search
func (h *SearchListingsHandler) SearchListings(w http.ResponseWriter, r *http.Request) {
	var req SearchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteJSONError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}

	filters, err := h.buildSearchFilters(req)
	if err != nil {
		WriteJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	result, err := h.service.GetListings(r.Context(), *filters)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	RespondWithJSON(w, http.StatusOK, result)
}

func (h *SearchListingsHandler) GetCount(w http.ResponseWriter, r *http.Request) {
	var req SearchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteJSONError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}

	filters, err := h.buildSearchFilters(req)
	if err != nil {
		WriteJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	count, err := h.service.GetListingsCount(r.Context(), *filters)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	RespondWithJSON(w, http.StatusOK, map[string]uint64{"total": count})
}

func WriteJSONError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)

	// формируем объект ошибки
	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}

func RespondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		http.Error(w, "Failed to marshal JSON response", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}
