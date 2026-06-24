package storeadapter

import (
	"storage-service-refactor/internal/domain/valueobject"
)

// CategorySQL содержит куски SQL и функцию маппинга для конкретной категории
type CategorySQL struct {
	SelectFields string
	Joins        string
	// Эта функция возвращает указатели для row.Scan и функцию, которая потом соберет из них ValueObject
	GetScanArgs  func() (args []any, builder func() valueobject.CategoryAttributes)
}

func getCategorySQL(category valueobject.Category) CategorySQL {
	switch category {

	case valueobject.Apartment :
		return CategorySQL{
			SelectFields: `
				, apt.rooms, apt.floor, apt.building_floors, apt.year_built, apt.area_total,
				apt.area_living, apt.area_kitchen, apt.ceiling_height, apt.is_new_build, apt.price_per_square_meter, apt.price_total_for_min_days,	
				dict_repair.sys_name AS repair_key,
				dict_bath.sys_name AS bathroom_key,
				dict_balc.sys_name AS balcony_key,
				dict_wall.sys_name AS wall_key
			`,
			Joins: `
				LEFT JOIN apartments apt ON apt.id = gp.id
				LEFT JOIN dict_repair_types dict_repair ON dict_repair.id = apt.repair_type_id
				LEFT JOIN dict_bathroom_types dict_bath ON dict_bath.id = apt.bathroom_type_id
				LEFT JOIN dict_balcony_types dict_balc ON dict_balc.id = apt.balcony_type_id
				LEFT JOIN dict_wall_materials dict_wall ON dict_wall.id = apt.wall_material_id
			`,
			GetScanArgs: func() ([]any, func() valueobject.CategoryAttributes) {
				// Переменные, в которые Scan запишет данные из БД
				var rooms, floor, bFloors, yearBuilt *int
				var areaTotal, areaLiving, areaKitchen, ceilingHeight, pricePerSqM, priceTotalForMinDays *float64
				var isNewBuild *bool
				var repairKey, bathroomKey, balconyKey, wallKey *string

				// Массив указателей для функции Scan()
				args := []any{
					&rooms, &floor, &bFloors, &yearBuilt, &areaTotal,
					&areaLiving, &areaKitchen, &ceilingHeight, &isNewBuild, &pricePerSqM, &priceTotalForMinDays,
					&repairKey, &bathroomKey, &balconyKey, &wallKey,
				}

				// Функция, которая вызывается ПОСЛЕ успешного Scan, чтобы собрать Доменный объект
				builder := func() valueobject.CategoryAttributes {
					attr, _ := valueobject.NewApartmentAttributes(
						rooms, floor, bFloors, yearBuilt,
						areaTotal, areaLiving, areaKitchen, ceilingHeight,
						isNewBuild, pricePerSqM, priceTotalForMinDays,
						repairKey, bathroomKey, balconyKey, wallKey,
					)
					return attr
				}
				return args, builder
			},
		}

	case valueobject.House:
		return CategorySQL{
			SelectFields: `
				, h.area_total, h.area_living, h.area_kitchen, h.area_plot,
				h.rooms, h.building_floors, h.year_built, h.completion_percent,
				h.has_electricity, h.has_hot_water,
				dict_wall.sys_name AS wall_key,
				dict_house.sys_name AS house_type_key,
				dict_roof.sys_name AS roof_key,
				dict_water.sys_name AS water_key,
				dict_heating.sys_name AS heating_key,
				dict_sewage.sys_name AS sewage_key,
				dict_gas.sys_name AS gas_key,
				dict_land.sys_name AS land_rights_key,
				dict_repair.sys_name AS repair_key,
				dict_bath.sys_name AS bathroom_key
			`,
			Joins: `
				LEFT JOIN houses h ON h.property_id = gp.id
				LEFT JOIN dict_wall_materials dict_wall ON dict_wall.id = h.wall_material_id
				LEFT JOIN dict_house_types dict_house ON dict_house.id = h.house_type_id
				LEFT JOIN dict_roof_materials dict_roof ON dict_roof.id = h.roof_material_id
				LEFT JOIN dict_water_types dict_water ON dict_water.id = h.water_type_id
				LEFT JOIN dict_heating_types dict_heating ON dict_heating.id = h.heating_type_id
				LEFT JOIN dict_sewage_types dict_sewage ON dict_sewage.id = h.sewage_type_id
				LEFT JOIN dict_gas_types dict_gas ON dict_gas.id = h.gas_type_id
				LEFT JOIN dict_land_rights dict_land ON dict_land.id = h.land_rights_id
				LEFT JOIN dict_repair_types dict_repair ON dict_repair.id = h.repair_type_id
				LEFT JOIN dict_bathroom_types dict_bath ON dict_bath.id = h.bathroom_type_id
			`,
			GetScanArgs: func() ([]any, func() valueobject.CategoryAttributes) {
				var areaTotal, areaLiving, areaKitchen, areaPlot *float64
				var rooms, bFloors, yearBuilt, completion *int
				var hasElectricity, hasHotWater *bool
				var wallKey, houseTypeKey, roofKey, waterKey, heatingKey, sewageKey, gasKey, landRightsKey, repairKey, bathKey *string

				args := []any{
					&areaTotal, &areaLiving, &areaKitchen, &areaPlot,
					&rooms, &bFloors, &yearBuilt, &completion,
					&hasElectricity, &hasHotWater,
					&wallKey, &houseTypeKey, &roofKey, &waterKey,
					&heatingKey, &sewageKey, &gasKey, &landRightsKey,
					&repairKey, &bathKey,
				}

				builder := func() valueobject.CategoryAttributes {
					attr, _ := valueobject.NewHouseAttributes(
						areaTotal, areaLiving, areaKitchen, areaPlot,
						rooms, bFloors, yearBuilt, completion, hasElectricity, hasHotWater,
						wallKey, houseTypeKey, roofKey, waterKey, heatingKey, sewageKey, 
						gasKey, landRightsKey, repairKey, bathKey,
					)
					return attr
				}
				return args, builder
			},
		}

	case valueobject.Commercial:
		return CategorySQL{
			SelectFields: `
				, c.area_total_min, c.area_total_max, c.floor, c.building_floors,
				c.rooms_min, c.rooms_max, c.provides_legal_address,
				c.has_water, c.has_heating, c.has_electricity, c.has_sewage,
				dict_comm.sys_name AS comm_type_key,
				dict_repair.sys_name AS repair_key
			`,
			Joins: `
				LEFT JOIN commercials c ON c.property_id = gp.id
				LEFT JOIN dict_commercial_types dict_comm ON dict_comm.id = c.commercial_type_id
				LEFT JOIN dict_repair_types dict_repair ON dict_repair.id = c.repair_type_id
			`,
			GetScanArgs: func() ([]any, func() valueobject.CategoryAttributes) {
				var areaMin, areaMax *float64
				var floor, bFloors, roomsMin, roomsMax *int
				var legalAddr, water, heating, electricity, sewage *bool
				var commTypeKey, repairKey *string

				args := []any{
					&areaMin, &areaMax, &floor, &bFloors,
					&roomsMin, &roomsMax, &legalAddr,
					&water, &heating, &electricity, &sewage,
					&commTypeKey, &repairKey,
				}

				builder := func() valueobject.CategoryAttributes {
					attr, _ := valueobject.NewCommercialAttributes(
						areaMin, areaMax, floor, bFloors, roomsMin, roomsMax,
						legalAddr, water, heating, electricity, sewage,
						commTypeKey, repairKey,
					)
					return attr
				}
				return args, builder
			},
		}

	case valueobject.GarageAndParking:
		return CategorySQL{
			SelectFields: `
				, gp_cat.area_total_min, gp_cat.area_total_max, 
				gp_cat.has_electricity, gp_cat.has_water,
				dict_gar.sys_name AS garage_type_key,
				dict_park.sys_name AS parking_type_key,
				dict_wall.sys_name AS wall_key,
				dict_heat.sys_name AS heating_key
			`,
			Joins: `
				LEFT JOIN garages_and_parkings gp_cat ON gp_cat.property_id = gp.id
				LEFT JOIN dict_garage_types dict_gar ON dict_gar.id = gp_cat.garage_type_id
				LEFT JOIN dict_parking_types dict_park ON dict_park.id = gp_cat.parking_type_id
				LEFT JOIN dict_wall_materials dict_wall ON dict_wall.id = gp_cat.wall_material_id
				LEFT JOIN dict_heating_types dict_heat ON dict_heat.id = gp_cat.heating_type_id
			`,
			GetScanArgs: func() ([]any, func() valueobject.CategoryAttributes) {
				var areaMin, areaMax *float64
				var electric, water *bool
				var garageType, parkingType, wallKey, heatingKey *string

				args := []any{
					&areaMin, &areaMax, &electric, &water,
					&garageType, &parkingType, &wallKey, &heatingKey,
				}

				builder := func() valueobject.CategoryAttributes {
					attr, _ := valueobject.NewGarageAttributes(
						areaMin, areaMax, electric, water,
						garageType, parkingType, wallKey, heatingKey,
					)
					return attr
				}
				return args, builder
			},
		}

	case valueobject.Plot:
		return CategorySQL{
			SelectFields: `
				, pl.area_plot, pl.has_electricity,
				dict_water.sys_name AS water_key,
				dict_gas.sys_name AS gas_key,
				dict_sewage.sys_name AS sewage_key,
				dict_land.sys_name AS land_rights_key
			`,
			Joins: `
				LEFT JOIN plots pl ON pl.property_id = gp.id
				LEFT JOIN dict_water_types dict_water ON dict_water.id = pl.water_type_id
				LEFT JOIN dict_gas_types dict_gas ON dict_gas.id = pl.gas_type_id
				LEFT JOIN dict_sewage_types dict_sewage ON dict_sewage.id = pl.sewage_type_id
				LEFT JOIN dict_land_rights dict_land ON dict_land.id = pl.land_rights_id
			`,
			GetScanArgs: func() ([]any, func() valueobject.CategoryAttributes) {
				var areaPlot *float64
				var electric *bool
				var waterKey, gasKey, sewageKey, landRightsKey *string

				args := []any{
					&areaPlot, &electric,
					&waterKey, &gasKey, &sewageKey, &landRightsKey,
				}

				builder := func() valueobject.CategoryAttributes {
					attr, _ := valueobject.NewPlotAttributes(
						areaPlot, electric,
						waterKey, gasKey, sewageKey, landRightsKey,
					)
					return attr
				}
				return args, builder
			},
		}

	case valueobject.Room:
		return CategorySQL{
			SelectFields: `
				, r.area_flat, r.area_kitchen, r.rooms_total,
				r.area_room, r.rooms_offered, r.flat_share,
				r.floor, r.building_floors, r.year_built, r.is_new_build, r.has_furniture,
				dict_repair.sys_name AS repair_key,
				dict_bath.sys_name AS bathroom_key,
				dict_balc.sys_name AS balcony_key,
				dict_wall.sys_name AS wall_key
			`,
			Joins: `
				LEFT JOIN rooms r ON r.property_id = gp.id
				LEFT JOIN dict_repair_types dict_repair ON dict_repair.id = r.repair_type_id
				LEFT JOIN dict_bathroom_types dict_bath ON dict_bath.id = r.bathroom_type_id
				LEFT JOIN dict_balcony_types dict_balc ON dict_balc.id = r.balcony_type_id
				LEFT JOIN dict_wall_materials dict_wall ON dict_wall.id = r.wall_material_id
			`,
			GetScanArgs: func() ([]any, func() valueobject.CategoryAttributes) {
				var areaFlat, areaKitchen, areaRoom, flatShare *float64
				var roomsTotal, roomsOffered, floor, bFloors, yearBuilt *int
				var isNew, hasFurniture *bool
				var repairKey, bathKey, balconyKey, wallKey *string

				args := []any{
					&areaFlat, &areaKitchen, &roomsTotal,
					&areaRoom, &roomsOffered, &flatShare,
					&floor, &bFloors, &yearBuilt, &isNew, &hasFurniture,
					&repairKey, &bathKey, &balconyKey, &wallKey,
				}

				builder := func() valueobject.CategoryAttributes {
					attr, _ := valueobject.NewRoomAttributes(
						areaFlat, areaKitchen, roomsTotal,
						areaRoom, roomsOffered, flatShare,
						floor, bFloors, yearBuilt,
						isNew, hasFurniture,
						repairKey, bathKey, balconyKey, wallKey,
					)
					return attr
				}
				return args, builder
			},
		}

	case valueobject.NewBuilding:
		return CategorySQL{
			SelectFields: `
				, nb.developer_name, nb.is_completed, 
				nb.deadline_quarter, nb.deadline_year, 
				nb.floors_min, nb.floors_max, nb.is_share_participation,
				dict_wall.sys_name AS wall_key
			`,
			Joins: `
				LEFT JOIN new_buildings nb ON nb.property_id = gp.id
				LEFT JOIN dict_wall_materials dict_wall ON dict_wall.id = nb.wall_material_id
			`,
			GetScanArgs: func() ([]any, func() valueobject.CategoryAttributes) {
				var devName, wallKey *string
				var isCompleted, isShare *bool
				var dQuarter, dYear, fMin, fMax *int

				args := []any{
					&devName, &isCompleted, 
					&dQuarter, &dYear, 
					&fMin, &fMax, &isShare,
					&wallKey,
				}

				builder := func() valueobject.CategoryAttributes {
					attr, _ := valueobject.NewNewBuildingAttributes(
						devName, isCompleted, dQuarter, dYear,
						fMin, fMax, isShare, wallKey,
					)
					return attr
				}
				return args, builder
			},
		}

	case valueobject.Hotel:
		return CategorySQL{
			SelectFields: `
				, hot.check_in_time, hot.check_out_time, 
				hot.rooms_count, hot.max_capacity, 
				hot.has_parking, hot.has_pool, hot.has_sauna,
				dict_hot.sys_name AS hotel_type_key
			`,
			Joins: `
				LEFT JOIN hotels hot ON hot.property_id = gp.id
				LEFT JOIN dict_hotel_types dict_hot ON dict_hot.id = hot.hotel_type_id
			`,
			GetScanArgs: func() ([]any, func() valueobject.CategoryAttributes) {
				var checkIn, checkOut, hotelType *string
				var roomsCount, maxCapacity *int
				var hasParking, hasPool, hasSauna *bool

				args := []any{
					&checkIn, &checkOut, 
					&roomsCount, &maxCapacity, 
					&hasParking, &hasPool, &hasSauna,
					&hotelType,
				}

				builder := func() valueobject.CategoryAttributes {
					attr, _ := valueobject.NewHotelAttributes(
						checkIn, checkOut, roomsCount, maxCapacity,
						hasParking, hasPool, hasSauna, hotelType,
					)
					return attr
				}
				return args, builder
			},
		}

	default:
		// Если категория неизвестна (или нет специфики), возвращаем пустые строки
		return CategorySQL{
			SelectFields: "",
			Joins:        "",
			GetScanArgs: func() ([]any, func() valueobject.CategoryAttributes) {
				return []any{}, func() valueobject.CategoryAttributes { return nil }
			},
		}
	}
}