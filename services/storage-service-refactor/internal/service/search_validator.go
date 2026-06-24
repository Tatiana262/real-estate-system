package service

import (
	"fmt"
	"storage-service-refactor/internal/adapters/incomingport"
)

// validateSearchFilters проверяет логическую (бизнес) корректность фильтров
func validateSearchFilters(f *incomingport.SearchFilters) error {
	
	if f.MinPriceUSD != nil && f.MaxPriceUSD != nil {
		if *f.MinPriceUSD > *f.MaxPriceUSD {
			return fmt.Errorf("min_price_usd cannot be strictly greater than max_price_usd")
		}
	}

	if f.MinPriceBYN != nil && f.MaxPriceBYN != nil {
		if *f.MinPriceBYN > *f.MaxPriceBYN {
			return fmt.Errorf("min_price_byn cannot be strictly greater than max_price_byn")
		}
	}

	if f.CategorySpecific == nil {
		return nil
	}

	// В зависимости от типа структуры (который подложил HTTP-адаптер), 
	// вызываем нужный валидатор.
	switch spec := f.CategorySpecific.(type) {
	
	case incomingport.ApartmentFilters:
		return validateApartmentFilters(spec)
		
	case incomingport.HouseFilters:
		return validateHouseFilters(spec)

	case incomingport.CommercialFilters:
		return validateCommercialFilters(spec)

	case incomingport.GarageFilters:
		return validateGarageFilters(spec)

	case incomingport.PlotFilters:
		return validatePlotFilters(spec)

	case incomingport.RoomFilters:
		return validateRoomFilters(spec)

	case incomingport.NewBuildingFilters:
		return validateNewBuildingFilters(spec)

	case incomingport.HotelFilters:
		return validateHotelFilters(spec)

	default:
		return fmt.Errorf("unknown specific filters type for category %s", f.Category)
	}
}

// validateApartmentFilters проверяет логику только для квартир
func validateApartmentFilters(f incomingport.ApartmentFilters) error {
	
	if f.FloorMin != nil && f.FloorMax != nil {
		if *f.FloorMin > *f.FloorMax {
			return fmt.Errorf("floor_min cannot be strictly greater than floor_max")
		}
	}

	if f.BuildingFloorsMin != nil && f.BuildingFloorsMax != nil {
		if *f.BuildingFloorsMin > *f.BuildingFloorsMax {
			return fmt.Errorf("building_floors_min cannot be strictly greater than building_floors_max")
		}
	}

	if f.FloorMin != nil && f.BuildingFloorsMax != nil {
		if *f.FloorMin > *f.BuildingFloorsMax {
			return fmt.Errorf("floor_min cannot be greater than maximum building floors")
		}
	}

	if f.AreaTotalMin != nil && f.AreaTotalMax != nil {
		if *f.AreaTotalMin > *f.AreaTotalMax {
			return fmt.Errorf("area_total_min cannot be greater than area_total_max")
		}
	}
	if f.AreaLivingMin != nil && f.AreaLivingMax != nil {
		if *f.AreaLivingMin > *f.AreaLivingMax {
			return fmt.Errorf("area_living_min cannot be greater than area_living_max")
		}
	}

	return nil
}


func validateHouseFilters(f incomingport.HouseFilters) error {
	// Проверка этажности
	if f.BuildingFloorsMin != nil && f.BuildingFloorsMax != nil {
		if *f.BuildingFloorsMin > *f.BuildingFloorsMax {
			return fmt.Errorf("building_floors_min cannot be greater than building_floors_max")
		}
	}

	// Проверка года постройки
	if f.YearBuiltMin != nil && f.YearBuiltMax != nil {
		if *f.YearBuiltMin > *f.YearBuiltMax {
			return fmt.Errorf("year_built_min cannot be greater than year_built_max")
		}
	}

	// Проверка процента готовности (недострои)
	if f.CompletionPercentMin != nil && f.CompletionPercentMax != nil {
		if *f.CompletionPercentMin > *f.CompletionPercentMax {
			return fmt.Errorf("completion_percent_min cannot be greater than completion_percent_max")
		}
	}

	// Проверки площадей (Общая, Жилая, Кухня)
	if f.AreaTotalMin != nil && f.AreaTotalMax != nil {
		if *f.AreaTotalMin > *f.AreaTotalMax {
			return fmt.Errorf("area_total_min cannot be greater than area_total_max")
		}
	}
	if f.AreaLivingMin != nil && f.AreaLivingMax != nil {
		if *f.AreaLivingMin > *f.AreaLivingMax {
			return fmt.Errorf("area_living_min cannot be greater than area_living_max")
		}
	}
	if f.AreaKitchenMin != nil && f.AreaKitchenMax != nil {
		if *f.AreaKitchenMin > *f.AreaKitchenMax {
			return fmt.Errorf("area_kitchen_min cannot be greater than area_kitchen_max")
		}
	}

	// Специфично для домов: Площадь участка
	if f.AreaPlotMin != nil && f.AreaPlotMax != nil {
		if *f.AreaPlotMin > *f.AreaPlotMax {
			return fmt.Errorf("area_plot_min cannot be greater than area_plot_max")
		}
	}

	return nil
}


func validateCommercialFilters(f incomingport.CommercialFilters) error {
	// Этаж
	if f.FloorMin != nil && f.FloorMax != nil {
		if *f.FloorMin > *f.FloorMax {
			return fmt.Errorf("floor_min cannot be greater than floor_max")
		}
	}

	// Комнаты
	if f.RoomsMin != nil && f.RoomsMax != nil {
		if *f.RoomsMin > *f.RoomsMax {
			return fmt.Errorf("rooms_min cannot be greater than rooms_max")
		}
	}

	// Площади
	if f.AreaTotalMin != nil && f.AreaTotalMax != nil {
		if *f.AreaTotalMin > *f.AreaTotalMax {
			return fmt.Errorf("area_total_min cannot be greater than area_total_max")
		}
	}

	return nil
}


func validateGarageFilters(f incomingport.GarageFilters) error {
	
	// Проверка площадей: минимальная площадь не может быть больше максимальной
	if f.AreaTotalMin != nil && f.AreaTotalMax != nil {
		if *f.AreaTotalMin > *f.AreaTotalMax {
			return fmt.Errorf("area_total_min cannot be greater than area_total_max")
		}
	}

	return nil
}


func validatePlotFilters(f incomingport.PlotFilters) error {

	if f.AreaPlotMin != nil && f.AreaPlotMax != nil {
		if *f.AreaPlotMin > *f.AreaPlotMax {
			return fmt.Errorf("area_plot_min cannot be greater than area_plot_max")
		}
	}

	return nil
}


func validateRoomFilters(f incomingport.RoomFilters) error {
	
	// 1. Проверка этажей
	if f.FloorMin != nil && f.FloorMax != nil {
		if *f.FloorMin > *f.FloorMax {
			return fmt.Errorf("floor_min cannot be strictly greater than floor_max")
		}
	}

	if f.BuildingFloorsMin != nil && f.BuildingFloorsMax != nil {
		if *f.BuildingFloorsMin > *f.BuildingFloorsMax {
			return fmt.Errorf("building_floors_min cannot be strictly greater than building_floors_max")
		}
	}

	// Кросс-проверка: этаж не может быть выше этажности дома
	if f.FloorMin != nil && f.BuildingFloorsMax != nil {
		if *f.FloorMin > *f.BuildingFloorsMax {
			return fmt.Errorf("floor_min cannot be greater than maximum building floors")
		}
	}

	// 2. Проверка площади комнаты
	if f.AreaRoomMin != nil && f.AreaRoomMax != nil {
		if *f.AreaRoomMin > *f.AreaRoomMax {
			return fmt.Errorf("area_room_min cannot be greater than area_room_max")
		}
	}

	// 3. Проверка года постройки
	if f.YearBuiltMin != nil && f.YearBuiltMax != nil {
		if *f.YearBuiltMin > *f.YearBuiltMax {
			return fmt.Errorf("year_built_min cannot be greater than year_built_max")
		}
	}

	return nil
}


func validateNewBuildingFilters(f incomingport.NewBuildingFilters) error {
	if f.DeadlineYearMin != nil && f.DeadlineYearMax != nil {
		if *f.DeadlineYearMin > *f.DeadlineYearMax {
			return fmt.Errorf("deadline_year_min cannot be greater than deadline_year_max")
		}
	}
	return nil
}


func validateHotelFilters(f incomingport.HotelFilters) error {
	if f.RoomsCountMin != nil && f.RoomsCountMax != nil {
		if *f.RoomsCountMin > *f.RoomsCountMax {
			return fmt.Errorf("rooms_count_min cannot be greater than rooms_count_max")
		}
	}
	
	return nil
}