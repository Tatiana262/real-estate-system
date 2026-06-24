package searchadapter

import (
	"regexp"
	"strings"

	"storage-service-refactor/internal/adapters/incomingport"

	sq "github.com/Masterminds/squirrel"
)

const maxFilteredRooms = 5

var (
	reOr = regexp.MustCompile(`(?i)(^|\s)или(\s|$)`)
	reNot = regexp.MustCompile(`(?i)(^|\s)(?:не|без)\s+`)
)

func preprocessSearchQuery(query *string) {
	if query == nil || *query == "" {
		return
	}

	q := *query

	q = reOr.ReplaceAllString(q, "${1}OR${2}")

	q = reNot.ReplaceAllString(q, "${1}-")

	q = strings.Join(strings.Fields(q), " ")

	*query = q
}

// Инициализируем билдер для PostgreSQL (использует $1, $2 вместо ?)
var psql = sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

func buildSearchQuery(filters incomingport.SearchFilters, isCountQuery bool) sq.SelectBuilder {
	var query sq.SelectBuilder

	// 1. ВЫБОР ПОЛЕЙ
	if isCountQuery {
		query = psql.Select("COUNT(1)").From("general_properties gp")
	} else {
		// Для ленты нам нужен только raw_payload, чтобы отдать его фронту
		query = psql.Select(
			"gp.master_object_id",
			"m.duplicates_count",
			"gp.price_usd",
			"gp.price_byn",
			"gp.price_type",

			"gp.raw_payload ->> 'address' AS address", 
			"gp.raw_payload ->> 'title' AS title", 
			"gp.parsed_at",

			"gp.raw_payload -> 'images' AS images_json",
		).From("general_properties gp") // || jsonb_build_object('source', gp.source)

		query = query.Join("master_objects m ON m.id = gp.master_object_id")
	}

	// 2. ОБЯЗАТЕЛЬНЫЕ УСЛОВИЯ (Бизнес-логика ленты)
	// Мы всегда показываем только лучшие дубликаты и только активные объявления
	query = query.Where(sq.Eq{
		"gp.is_best_in_cluster": true,
		"gp.status":             "active",
	})

	// 3. ОБЩИЕ ФИЛЬТРЫ (Table: general_properties)

	// Фильтр по категории (через подзапрос, чтобы не знать ID в коде)
	if filters.Category != "" {
		query = query.Where("gp.category_id = (SELECT id FROM dict_categories WHERE sys_name = ?)", filters.Category)
	}

	// Тип сделки и Тип продавца (ENUMы в Postgres)
	if filters.DealType != nil {
		query = query.Where(sq.Eq{"gp.deal_type": *filters.DealType})
	}
	if filters.SellerType != nil {
		query = query.Where(sq.Eq{"gp.seller_type": *filters.SellerType})
	}

	// Локация
	if filters.Region != nil {
		query = query.Where("gp.region_id = (SELECT id FROM dict_regions WHERE sys_name = ?)", *filters.Region)
	}
	if filters.District != nil {
		query = query.Where(sq.Eq{"gp.osm_district": *filters.District})
	}
	if filters.Locality != nil {
		query = query.Where(sq.Eq{"gp.osm_locality": *filters.Locality})
	}
	if filters.Subdistrict != nil {
		query = query.Where(sq.Eq{"gp.osm_subdistrict": *filters.Subdistrict})
	}
	if filters.Microdistrict != nil {
		query = query.Where(sq.Eq{"gp.osm_microdistrict": *filters.Microdistrict})
	}

	// Цены в USD
	if filters.MinPriceUSD != nil {
		query = query.Where(sq.GtOrEq{"gp.price_usd": *filters.MinPriceUSD})
	}
	if filters.MaxPriceUSD != nil {
		query = query.Where(sq.LtOrEq{"gp.price_usd": *filters.MaxPriceUSD})
	}

	// Цены в BYN
	if filters.MinPriceBYN != nil {
		query = query.Where(sq.GtOrEq{"gp.price_byn": *filters.MinPriceBYN})
	}
	if filters.MaxPriceBYN != nil {
		query = query.Where(sq.LtOrEq{"gp.price_byn": *filters.MaxPriceBYN})
	}

	// Полнотекстовый поиск (tsvector)
	if filters.SearchQuery != nil && *filters.SearchQuery != "" {
		preprocessSearchQuery(filters.SearchQuery)
		query = query.Where("gp.search_vector @@ websearch_to_tsquery('russian', ?)", *filters.SearchQuery)
	}

	// 4. СПЕЦИФИЧНЫЕ ФИЛЬТРЫ КАТЕГОРИЙ (Полиморфная часть)
	if filters.CategorySpecific != nil {
		switch spec := filters.CategorySpecific.(type) {
		case incomingport.ApartmentFilters:
			query = applyApartmentFilters(query, spec)
		case incomingport.HouseFilters:
			query = applyHouseFilters(query, spec)
		case incomingport.CommercialFilters:
			query = applyCommercialFilters(query, spec)
		case incomingport.GarageFilters:
			query = applyGarageFilters(query, spec)
		case incomingport.PlotFilters:
			query = applyPlotFilters(query, spec)
		case incomingport.RoomFilters:
			query = applyRoomFilters(query, spec)
		case incomingport.NewBuildingFilters:
			query = applyNewBuildingFilters(query, spec)
		case incomingport.HotelFilters:
			query = applyHotelFilters(query, spec)
		}
	}

	return query
}

// applyApartmentFilters добавляет JOIN и WHERE для квартир
func applyApartmentFilters(query sq.SelectBuilder, f incomingport.ApartmentFilters) sq.SelectBuilder {
	// Присоединяем таблицу квартир
	query = query.Join("apartments apt ON apt.id = gp.id")

	// Количество комнат (используем WHERE IN)
	if len(f.Rooms) > 0 {
		var exactRooms []int
		hasFivePlus := false

		// Разделяем массив на "точные значения" и "5+"
		for _, room := range f.Rooms {
			if room >= maxFilteredRooms {
				hasFivePlus = true
			} else {
				exactRooms = append(exactRooms, room)
			}
		}

		// Строим SQL условие
		if hasFivePlus && len(exactRooms) > 0 {
			// Случай: выбрали и "1, 2", и "5+"
			// SQL: (apt.rooms IN (1, 2) OR apt.rooms >= 5)
			query = query.Where(sq.Or{
				sq.Eq{"apt.rooms": exactRooms},
				sq.GtOrEq{"apt.rooms": maxFilteredRooms},
			})
		} else if hasFivePlus && len(exactRooms) == 0 {
			// Случай: выбрали ТОЛЬКО "5+"
			// SQL: apt.rooms >= 5
			query = query.Where(sq.GtOrEq{"apt.rooms": maxFilteredRooms})
		} else {
			// Случай: выбрали только точные значения (например, "1, 2, 3")
			// SQL: apt.rooms IN (1, 2, 3)
			query = query.Where(sq.Eq{"apt.rooms": exactRooms})
		}
	}

	// Этаж
	if f.FloorMin != nil {
		query = query.Where(sq.GtOrEq{"apt.floor": *f.FloorMin})
	}
	if f.FloorMax != nil {
		query = query.Where(sq.LtOrEq{"apt.floor": *f.FloorMax})
	}

	// Общая этажность дома
	if f.BuildingFloorsMin != nil {
		query = query.Where(sq.GtOrEq{"apt.building_floors": *f.BuildingFloorsMin})
	}
	if f.BuildingFloorsMax != nil {
		query = query.Where(sq.LtOrEq{"apt.building_floors": *f.BuildingFloorsMax})
	}

	// Год постройки
	if f.YearBuiltMin != nil {
		query = query.Where(sq.GtOrEq{"apt.year_built": *f.YearBuiltMin})
	}
	if f.YearBuiltMax != nil {
		query = query.Where(sq.LtOrEq{"apt.year_built": *f.YearBuiltMax})
	}

	// Площади
	if f.AreaTotalMin != nil {
		query = query.Where(sq.GtOrEq{"apt.area_total": *f.AreaTotalMin})
	}
	if f.AreaTotalMax != nil {
		query = query.Where(sq.LtOrEq{"apt.area_total": *f.AreaTotalMax})
	}

	if f.AreaLivingMin != nil {
		query = query.Where(sq.GtOrEq{"apt.area_living": *f.AreaLivingMin})
	}
	if f.AreaLivingMax != nil {
		query = query.Where(sq.LtOrEq{"apt.area_living": *f.AreaLivingMax})
	}

	if f.AreaKitchenMin != nil {
		query = query.Where(sq.GtOrEq{"apt.area_kitchen": *f.AreaKitchenMin})
	}
	if f.AreaKitchenMax != nil {
		query = query.Where(sq.LtOrEq{"apt.area_kitchen": *f.AreaKitchenMax})
	}

	// высота потолков
	if f.CeilingHeightMin != nil {
		query = query.Where(sq.GtOrEq{"apt.ceiling_height": *f.CeilingHeightMin})
	}
	if f.CeilingHeightMax != nil {
		query = query.Where(sq.LtOrEq{"apt.ceiling_height": *f.CeilingHeightMax})
	}

	// Новостройка (Boolean)
	if f.IsNewBuild != nil {
		query = query.Where(sq.Eq{"apt.is_new_build": *f.IsNewBuild})
	}

	if f.MinPricePerM2USD != nil {
		query = query.Where(sq.GtOrEq{"apt.price_per_square_meter": *f.MinPricePerM2USD})
	}
	if f.MaxPricePerM2USD != nil {
		query = query.Where(sq.LtOrEq{"apt.price_per_square_meter": *f.MaxPricePerM2USD})
	}

	if f.MinPriceForAvailableMinDays != nil {
		query = query.Where(sq.GtOrEq{"apt.price_total_for_min_days": *f.MinPriceForAvailableMinDays})
	}
	if f.MaxPriceForAvailableMinDays != nil {
		query = query.Where(sq.LtOrEq{"apt.price_total_for_min_days": *f.MaxPriceForAvailableMinDays})
	}

	if len(f.RepairTypes) > 0 {
		// Используем ANY(?) для передачи слайса строк в подзапрос
		query = query.Where("apt.repair_type_id IN (SELECT id FROM dict_repair_types WHERE sys_name = ANY(?))", f.RepairTypes)
	}

	if len(f.BathroomTypes) > 0 {
		query = query.Where("apt.bathroom_type_id IN (SELECT id FROM dict_bathroom_types WHERE sys_name = ANY(?))", f.BathroomTypes)
	}

	if len(f.BalconyTypes) > 0 {
		query = query.Where("apt.balcony_type_id IN (SELECT id FROM dict_balcony_types WHERE sys_name = ANY(?))", f.BalconyTypes)
	}

	if len(f.WallMaterials) > 0 {
		query = query.Where("apt.wall_material_id IN (SELECT id FROM dict_wall_materials WHERE sys_name = ANY(?))", f.WallMaterials)
	}

	return query
}

// applyHouseFilters - заготовка для домов
func applyHouseFilters(query sq.SelectBuilder, f incomingport.HouseFilters) sq.SelectBuilder {
	// Присоединяем таблицу домов
	query = query.Join("houses h ON h.property_id = gp.id") // Внимание: в вашей SQL-схеме Primary Key назван property_id, а не id!

	// 1. КОМНАТЫ (Аналогичная логика "5+")
	if len(f.Rooms) > 0 {
		var exactRooms []int
		hasFivePlus := false

		for _, room := range f.Rooms {
			if room >= maxFilteredRooms {
				hasFivePlus = true
			} else {
				exactRooms = append(exactRooms, room)
			}
		}

		if hasFivePlus && len(exactRooms) > 0 {
			query = query.Where(sq.Or{
				sq.Eq{"h.rooms": exactRooms},
				sq.GtOrEq{"h.rooms": maxFilteredRooms},
			})
		} else if hasFivePlus && len(exactRooms) == 0 {
			query = query.Where(sq.GtOrEq{"h.rooms": maxFilteredRooms})
		} else {
			query = query.Where(sq.Eq{"h.rooms": exactRooms})
		}
	}

	// 2. ЧИСЛОВЫЕ ПАРАМЕТРЫ (Min/Max)
	
	// Этажность (для домов обычно это 1, 2 или 3 этажа)
	if f.BuildingFloorsMin != nil {
		query = query.Where(sq.GtOrEq{"h.building_floors": *f.BuildingFloorsMin})
	}
	if f.BuildingFloorsMax != nil {
		query = query.Where(sq.LtOrEq{"h.building_floors": *f.BuildingFloorsMax})
	}

	// Год постройки
	if f.YearBuiltMin != nil {
		query = query.Where(sq.GtOrEq{"h.year_built": *f.YearBuiltMin})
	}
	if f.YearBuiltMax != nil {
		query = query.Where(sq.LtOrEq{"h.year_built": *f.YearBuiltMax})
	}

	// Процент готовности (например, ищем недострои: от 50% до 90%)
	if f.CompletionPercentMin != nil {
		query = query.Where(sq.GtOrEq{"h.completion_percent": *f.CompletionPercentMin})
	}
	if f.CompletionPercentMax != nil {
		query = query.Where(sq.LtOrEq{"h.completion_percent": *f.CompletionPercentMax})
	}

	// 3. ПЛОЩАДИ
	
	// Площадь участка (критично для домов!)
	if f.AreaPlotMin != nil {
		query = query.Where(sq.GtOrEq{"h.area_plot": *f.AreaPlotMin})
	}
	if f.AreaPlotMax != nil {
		query = query.Where(sq.LtOrEq{"h.area_plot": *f.AreaPlotMax})
	}

	// Остальные площади
	if f.AreaTotalMin != nil {
		query = query.Where(sq.GtOrEq{"h.area_total": *f.AreaTotalMin})
	}
	if f.AreaTotalMax != nil {
		query = query.Where(sq.LtOrEq{"h.area_total": *f.AreaTotalMax})
	}
	if f.AreaLivingMin != nil {
		query = query.Where(sq.GtOrEq{"h.area_living": *f.AreaLivingMin})
	}
	if f.AreaLivingMax != nil {
		query = query.Where(sq.LtOrEq{"h.area_living": *f.AreaLivingMax})
	}
	if f.AreaKitchenMin != nil {
		query = query.Where(sq.GtOrEq{"h.area_kitchen": *f.AreaKitchenMin})
	}
	if f.AreaKitchenMax != nil {
		query = query.Where(sq.LtOrEq{"h.area_kitchen": *f.AreaKitchenMax})
	}

	// 4. БУЛЕВЫ (BOOLEAN) ФИЛЬТРЫ (Коммуникации)
	if f.HasElectricity != nil {
		query = query.Where(sq.Eq{"h.has_electricity": *f.HasElectricity})
	}
	if f.HasHotWater != nil {
		query = query.Where(sq.Eq{"h.has_hot_water": *f.HasHotWater})
	}

	// 5. МУЛЬТИ-СЕЛЕКТЫ (Справочники)
	// Используем подзапросы IN (SELECT id FROM dict_... WHERE sys_name = ANY(?))

	if len(f.HouseTypes) > 0 {
		query = query.Where("h.house_type_id IN (SELECT id FROM dict_house_types WHERE sys_name = ANY(?))", f.HouseTypes)
	}
	
	if len(f.WallMaterials) > 0 {
		query = query.Where("h.wall_material_id IN (SELECT id FROM dict_wall_materials WHERE sys_name = ANY(?))", f.WallMaterials)
	}

	if len(f.RoofMaterials) > 0 {
		query = query.Where("h.roof_material_id IN (SELECT id FROM dict_roof_materials WHERE sys_name = ANY(?))", f.RoofMaterials)
	}

	if len(f.WaterTypes) > 0 {
		query = query.Where("h.water_type_id IN (SELECT id FROM dict_water_types WHERE sys_name = ANY(?))", f.WaterTypes)
	}

	if len(f.HeatingTypes) > 0 {
		query = query.Where("h.heating_type_id IN (SELECT id FROM dict_heating_types WHERE sys_name = ANY(?))", f.HeatingTypes)
	}

	if len(f.SewageTypes) > 0 {
		query = query.Where("h.sewage_type_id IN (SELECT id FROM dict_sewage_types WHERE sys_name = ANY(?))", f.SewageTypes)
	}

	if len(f.GasTypes) > 0 {
		query = query.Where("h.gas_type_id IN (SELECT id FROM dict_gas_types WHERE sys_name = ANY(?))", f.GasTypes)
	}

	if len(f.LandRights) > 0 {
		query = query.Where("h.land_rights_id IN (SELECT id FROM dict_land_rights WHERE sys_name = ANY(?))", f.LandRights)
	}

	if len(f.RepairTypes) > 0 {
		query = query.Where("h.repair_type_id IN (SELECT id FROM dict_repair_types WHERE sys_name = ANY(?))", f.RepairTypes)
	}

	if len(f.BathroomTypes) > 0 {
		query = query.Where("h.bathroom_type_id IN (SELECT id FROM dict_bathroom_types WHERE sys_name = ANY(?))", f.BathroomTypes)
	}

	return query
}



func applyCommercialFilters(query sq.SelectBuilder, f incomingport.CommercialFilters) sq.SelectBuilder {
	query = query.Join("commercials c ON c.property_id = gp.id")

	if f.AreaTotalMin != nil {
		query = query.Where(sq.GtOrEq{"c.area_total_max": *f.AreaTotalMin})
	}
	if f.AreaTotalMax != nil {
		query = query.Where(sq.LtOrEq{"c.area_total_min": *f.AreaTotalMax})
	}

	if f.FloorMin != nil {
		query = query.Where(sq.GtOrEq{"c.floor": *f.FloorMin})
	}
	if f.FloorMax != nil {
		query = query.Where(sq.LtOrEq{"c.floor": *f.FloorMax})
	}

	if f.RoomsMin != nil {
		query = query.Where(sq.GtOrEq{"c.rooms_max": *f.RoomsMin})
	}
	if f.RoomsMax != nil {
		query = query.Where(sq.LtOrEq{"c.rooms_min": *f.RoomsMax})
	}

	
	if f.ProvidesLegalAddress != nil {
		query = query.Where(sq.Eq{"c.provides_legal_address": *f.ProvidesLegalAddress})
	}
	if f.HasWater != nil {
		query = query.Where(sq.Eq{"c.has_water": *f.HasWater})
	}
	if f.HasHeating != nil {
		query = query.Where(sq.Eq{"c.has_heating": *f.HasHeating})
	}
	if f.HasElectricity != nil {
		query = query.Where(sq.Eq{"c.has_electricity": *f.HasElectricity})
	}
	if f.HasSewage != nil {
		query = query.Where(sq.Eq{"c.has_sewage": *f.HasSewage})
	}

	if len(f.CommercialTypes) > 0 {
		query = query.Where("c.commercial_type_id IN (SELECT id FROM dict_commercial_types WHERE sys_name = ANY(?))", f.CommercialTypes)
	}
	if len(f.RepairTypes) > 0 {
		query = query.Where("c.repair_type_id IN (SELECT id FROM dict_repair_types WHERE sys_name = ANY(?))", f.RepairTypes)
	}

	return query
}



func applyGarageFilters(query sq.SelectBuilder, f incomingport.GarageFilters) sq.SelectBuilder {
	query = query.Join("garages_and_parkings gp_cat ON gp_cat.property_id = gp.id")

	if f.AreaTotalMin != nil {
		query = query.Where(sq.GtOrEq{"c.area_total_max": *f.AreaTotalMin})
	}
	if f.AreaTotalMax != nil {
		query = query.Where(sq.LtOrEq{"c.area_total_min": *f.AreaTotalMax})
	}

	if f.HasElectricity != nil {
		query = query.Where(sq.Eq{"gp_cat.has_electricity": *f.HasElectricity})
	}
	if f.HasWater != nil {
		query = query.Where(sq.Eq{"gp_cat.has_water": *f.HasWater})
	}

	if len(f.GarageTypes) > 0 {
		query = query.Where("gp_cat.garage_type_id IN (SELECT id FROM dict_garage_types WHERE sys_name = ANY(?))", f.GarageTypes)
	}
	if len(f.ParkingTypes) > 0 {
		query = query.Where("gp_cat.parking_type_id IN (SELECT id FROM dict_parking_types WHERE sys_name = ANY(?))", f.ParkingTypes)
	}
	if len(f.HeatingTypes) > 0 {
		query = query.Where("gp_cat.heating_type_id IN (SELECT id FROM dict_heating_types WHERE sys_name = ANY(?))", f.HeatingTypes)
	}

	return query
}


func applyPlotFilters(query sq.SelectBuilder, f incomingport.PlotFilters) sq.SelectBuilder {
	query = query.Join("plots pl ON pl.property_id = gp.id")

	// Площадь участка (здесь конкретные значения в БД, а не диапазоны, как у коммерции!)
	if f.AreaPlotMin != nil {
		query = query.Where(sq.GtOrEq{"pl.area_plot": *f.AreaPlotMin})
	}
	if f.AreaPlotMax != nil {
		query = query.Where(sq.LtOrEq{"pl.area_plot": *f.AreaPlotMax})
	}

	// Электричество
	if f.HasElectricity != nil {
		query = query.Where(sq.Eq{"pl.has_electricity": *f.HasElectricity})
	}

	// Справочники
	if len(f.WaterTypes) > 0 {
		query = query.Where("pl.water_type_id IN (SELECT id FROM dict_water_types WHERE sys_name = ANY(?))", f.WaterTypes)
	}
	if len(f.GasTypes) > 0 {
		query = query.Where("pl.gas_type_id IN (SELECT id FROM dict_gas_types WHERE sys_name = ANY(?))", f.GasTypes)
	}
	if len(f.SewageTypes) > 0 {
		query = query.Where("pl.sewage_type_id IN (SELECT id FROM dict_sewage_types WHERE sys_name = ANY(?))", f.SewageTypes)
	}
	if len(f.LandRights) > 0 {
		query = query.Where("pl.land_rights_id IN (SELECT id FROM dict_land_rights WHERE sys_name = ANY(?))", f.LandRights)
	}

	return query
}


func applyRoomFilters(query sq.SelectBuilder, f incomingport.RoomFilters) sq.SelectBuilder {
	query = query.Join("rooms r ON r.property_id = gp.id")

	// Площадь комнаты (area_room)
	if f.AreaRoomMin != nil {
		query = query.Where(sq.GtOrEq{"r.area_room": *f.AreaRoomMin})
	}
	if f.AreaRoomMax != nil {
		query = query.Where(sq.LtOrEq{"r.area_room": *f.AreaRoomMax})
	}

	// Количество предлагаемых комнат
	if len(f.RoomsOffered) > 0 {
		query = query.Where("r.rooms_offered = ANY(?)", f.RoomsOffered)
	}

	// Всего комнат в квартире
	if len(f.RoomsTotal) > 0 {
		query = query.Where("r.rooms_total = ANY(?)", f.RoomsTotal)
	}

	// Этаж
	if f.FloorMin != nil {
		query = query.Where(sq.GtOrEq{"r.floor": *f.FloorMin})
	}
	if f.FloorMax != nil {
		query = query.Where(sq.LtOrEq{"r.floor": *f.FloorMax})
	}

	// Этажность дома
	if f.BuildingFloorsMin != nil {
		query = query.Where(sq.GtOrEq{"r.building_floors": *f.BuildingFloorsMin})
	}
	if f.BuildingFloorsMax != nil {
		query = query.Where(sq.LtOrEq{"r.building_floors": *f.BuildingFloorsMax})
	}

	// Год постройки
	if f.YearBuiltMin != nil {
		query = query.Where(sq.GtOrEq{"r.year_built": *f.YearBuiltMin})
	}
	if f.YearBuiltMax != nil {
		query = query.Where(sq.LtOrEq{"r.year_built": *f.YearBuiltMax})
	}

	// Мебель (Boolean)
	if f.HasFurniture != nil {
		query = query.Where(sq.Eq{"r.has_furniture": *f.HasFurniture})
	}

	// Справочники
	if len(f.RepairTypes) > 0 {
		query = query.Where("r.repair_type_id IN (SELECT id FROM dict_repair_types WHERE sys_name = ANY(?))", f.RepairTypes)
	}
	if len(f.BathroomTypes) > 0 {
		query = query.Where("r.bathroom_type_id IN (SELECT id FROM dict_bathroom_types WHERE sys_name = ANY(?))", f.BathroomTypes)
	}
	if len(f.BalconyTypes) > 0 {
		query = query.Where("r.balcony_type_id IN (SELECT id FROM dict_balcony_types WHERE sys_name = ANY(?))", f.BalconyTypes)
	}
	if len(f.WallMaterials) > 0 {
		query = query.Where("r.wall_material_id IN (SELECT id FROM dict_wall_materials WHERE sys_name = ANY(?))", f.WallMaterials)
	}

	return query
}


func applyNewBuildingFilters(query sq.SelectBuilder, f incomingport.NewBuildingFilters) sq.SelectBuilder {
	query = query.Join("new_buildings nb ON nb.property_id = gp.id")

	if f.DeveloperName != nil && *f.DeveloperName != "" {
		likePattern := "%" + *f.DeveloperName + "%"
		query = query.Where(sq.ILike{"nb.developer_name": likePattern})
	}

	if f.IsCompleted != nil {
		query = query.Where(sq.Eq{"nb.is_completed": *f.IsCompleted})
	}

	if f.IsShareParticipation != nil {
		query = query.Where(sq.Eq{"nb.is_share_participation": *f.IsShareParticipation})
	}

	if f.DeadlineYearMin != nil {
		query = query.Where(sq.GtOrEq{"nb.deadline_year": *f.DeadlineYearMin})
	}
	if f.DeadlineYearMax != nil {
		query = query.Where(sq.LtOrEq{"nb.deadline_year": *f.DeadlineYearMax})
	}

	if len(f.WallMaterials) > 0 {
		query = query.Where("nb.wall_material_id IN (SELECT id FROM dict_wall_materials WHERE sys_name = ANY(?))", f.WallMaterials)
	}

	return query
}


func applyHotelFilters(query sq.SelectBuilder, f incomingport.HotelFilters) sq.SelectBuilder {
	query = query.Join("hotels hot ON hot.property_id = gp.id")

	// Количество комнат в отеле (Диапазон)
	if f.RoomsCountMin != nil {
		query = query.Where(sq.GtOrEq{"hot.rooms_count": *f.RoomsCountMin})
	}
	if f.RoomsCountMax != nil {
		query = query.Where(sq.LtOrEq{"hot.rooms_count": *f.RoomsCountMax})
	}

	// Требуемая вместимость (Ищем отели, которые могут вместить Х и БОЛЕЕ гостей)
	if f.MaxCapacity != nil {
		query = query.Where(sq.GtOrEq{"hot.max_capacity": *f.MaxCapacity})
	}

	// Удобства (Булевы фильтры)
	if f.HasParking != nil {
		query = query.Where(sq.Eq{"hot.has_parking": *f.HasParking})
	}
	if f.HasPool != nil {
		query = query.Where(sq.Eq{"hot.has_pool": *f.HasPool})
	}
	if f.HasSauna != nil {
		query = query.Where(sq.Eq{"hot.has_sauna": *f.HasSauna})
	}

	// Справочник (Тип отеля/хостела/усадьбы)
	if len(f.HotelTypes) > 0 {
		query = query.Where("hot.hotel_type_id IN (SELECT id FROM dict_hotel_types WHERE sys_name = ANY(?))", f.HotelTypes)
	}

	return query
}