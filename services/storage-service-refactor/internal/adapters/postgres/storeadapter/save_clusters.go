package storeadapter

import (
	"context"
	"fmt"

	"storage-service-refactor/internal/contextkeys"
	"storage-service-refactor/internal/domain/aggregate"
	"storage-service-refactor/internal/domain/valueobject"
	"storage-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
	"github.com/pgvector/pgvector-go"
)

func (r *StoreAdapter) BulkSaveClusters(ctx context.Context, clusters []*aggregate.PropertyCluster) map[uuid.UUID]error {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"adapter": "PostgresAdapter",
		"method":  "BulkSaveClusters",
		"clusters_amount": len(clusters),
	})
	
	if len(clusters) == 0 {
		return nil
	}

	failedMap := make(map[uuid.UUID]error)

	for _, cluster := range clusters {
		err := r.saveSingleCluster(ctx, cluster)
		if err != nil {
			logger.Error(ctx, "Failed to save cluster", err, outgoingport.Fields{
				"cluster_id": cluster.ID,
			})
			failedMap[cluster.ID] = err
		}
	}

	return failedMap
}

func (r *StoreAdapter) saveSingleCluster(ctx context.Context, cluster *aggregate.PropertyCluster) error {
	// Вот здесь нам нужна транзакция!
	// Если мы сохранили master_objects, но упали на apartments, нужно откатить этот кластер.
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("%w: failed to begin transaction: %v", outgoingport.ErrDatabaseAccess, err)
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
			INSERT INTO master_objects (id, duplicates_count, created_at, updated_at)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (id) DO UPDATE SET 
				duplicates_count = EXCLUDED.duplicates_count,
				updated_at = EXCLUDED.updated_at
		`,
		cluster.ID,
		cluster.DuplicatesCount(),
		cluster.CreatedAt,
		cluster.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("%w: failed to save master: %v", outgoingport.ErrDatabaseAccess, err)
	}

	// 2. СОХРАНЯЕМ ПУБЛИКАЦИИ ВНУТРИ КЛАСТЕРА
	for _, pub := range cluster.GetPublications() {

		var pgEmb any
		if len(pub.Embedding) > 0 {
			pgEmb = pgvector.NewVector(pub.Embedding)
		}

		// Подготовка безопасных переменных для OSMAddress (защита от nil)
		regionCode := pub.OSMAddress.RegionSysName

		var osmDistrict, osmLocality, osmSubdistrict, osmMicrodistrict *string
		osmDistrict = pub.OSMAddress.District
		osmLocality = pub.OSMAddress.Locality
		osmSubdistrict = pub.OSMAddress.Subdistrict
		osmMicrodistrict = pub.OSMAddress.Microdistrict

		
		var dbCurrency *string
		if pub.Price.OriginalCurrency != "" {
			dbCurrency = &pub.Price.OriginalCurrency
		}

		// ЗАПРОС general_properties
		// Обратите внимание на кастинг ::status_enum и вложенный SELECT для category_id
		_, err = tx.Exec(ctx, `
				INSERT INTO general_properties (
					id, master_object_id, is_best_in_cluster, source, source_ad_id, ad_link,
					status, category_id, deal_type, price_usd, price_byn, currency,
					price_type, coordinates, region_id, osm_district, osm_locality,
					osm_subdistrict, osm_microdistrict, listed_at, parsed_at, archived_at, 
					seller_type, seller_name, raw_payload, embedding
				) VALUES (
					$1, $2, $3, $4::source_enum, $5, $6,
					$7::status_enum, (SELECT id FROM dict_categories WHERE sys_name = $8::category_enum), $9::deal_type_enum, $10, $11, $12,
					$13::price_type_enum, ST_SetSRID(ST_MakePoint($14, $15), 4326)::geography, (SELECT id FROM dict_regions WHERE sys_name = $16::region_enum), 
					$17, $18, $19, $20, $21, $22, $23, $24, 
					$25, $26, $27
				)
				ON CONFLICT (source, source_ad_id) DO UPDATE SET 
					master_object_id = EXCLUDED.master_object_id,
					is_best_in_cluster = EXCLUDED.is_best_in_cluster,
					ad_link = EXCLUDED.ad_link,
					status = EXCLUDED.status,
					price_usd = EXCLUDED.price_usd,
					price_byn = EXCLUDED.price_byn,
					currency = EXCLUDED.currency,
					price_type = EXCLUDED.price_type,
					listed_at = EXCLUDED.listed_at,
					parsed_at = EXCLUDED.parsed_at,
					archived_at = EXCLUDED.archived_at,
					seller_type = EXCLUDED.seller_type,
					seller_name = EXCLUDED.seller_name,
					raw_payload = COALESCE(EXCLUDED.raw_payload, general_properties.raw_payload),
					embedding = COALESCE(EXCLUDED.embedding, general_properties.embedding)
			`,
			pub.ID, cluster.ID, pub.IsBestInCluster, pub.SourceID.Source, pub.SourceID.SourceAdID, pub.AdLink,
			pub.Status, pub.Category, pub.DealType, pub.Price.USD, pub.Price.BYN, dbCurrency,
			pub.Price.Type, pub.Location.Longitude, pub.Location.Latitude,
			regionCode, osmDistrict, osmLocality, osmSubdistrict, osmMicrodistrict, pub.SourceListedAt,
			pub.ParsedAt, pub.ArchivedAt, pub.SellerType, pub.SellerName,
			pub.RawPayload, pgEmb,
		)
		if err != nil {
			return fmt.Errorf("%w: failed to save general_properties: %v", outgoingport.ErrDatabaseAccess, err)
		}

		// 3. СОХРАНЯЕМ СПЕЦИФИКУ В ЗАВИСИМОСТИ ОТ КАТЕГОРИИ
		// Используем Type Assertion для определения нужной таблицы
		switch attr := pub.Attributes.(type) {
		case valueobject.ApartmentAttributes:
			// Опять же, вложенные SELECT для поиска ID справочников по их sys_name
			_, err = tx.Exec(ctx, `
					INSERT INTO apartments (
						id, rooms, floor, building_floors, year_built, area_total,
						area_living, area_kitchen, ceiling_height, is_new_build,
						price_per_square_meter, price_total_for_min_days,
						repair_type_id, bathroom_type_id, balcony_type_id, wall_material_id
					) VALUES (
						$1, $2, $3, $4, $5, $6,
						$7, $8, $9, $10,
						$11, $12, 
						(SELECT id FROM dict_repair_types WHERE sys_name = $13),
						(SELECT id FROM dict_bathroom_types WHERE sys_name = $14),
						(SELECT id FROM dict_balcony_types WHERE sys_name = $15),
						(SELECT id FROM dict_wall_materials WHERE sys_name = $16)
					)
					ON CONFLICT (id) DO UPDATE SET 
						rooms = EXCLUDED.rooms, 
						floor = EXCLUDED.floor, 
						building_floors = EXCLUDED.building_floors,
						year_built = EXCLUDED.year_built, 
						area_total = EXCLUDED.area_total,
						area_living = EXCLUDED.area_living, 
						area_kitchen = EXCLUDED.area_kitchen,
						ceiling_height = EXCLUDED.ceiling_height, 
						is_new_build = EXCLUDED.is_new_build,
						price_per_square_meter = EXCLUDED.price_per_square_meter,
						price_total_for_min_days = EXCLUDED.price_total_for_min_days,
						repair_type_id = EXCLUDED.repair_type_id,
						bathroom_type_id = EXCLUDED.bathroom_type_id,
						balcony_type_id = EXCLUDED.balcony_type_id,
						wall_material_id = EXCLUDED.wall_material_id
				`,
				pub.ID, attr.Rooms, attr.Floor, attr.BuildingFloors, attr.YearBuilt, attr.AreaTotal,
				attr.AreaLiving, attr.AreaKitchen, attr.CeilingHeight, attr.IsNewBuild,
				attr.PricePerSquareMeter, attr.PriceTotalForMinDays,
				attr.RepairTypeKey, attr.BathroomTypeKey, attr.BalconyTypeKey, attr.WallMaterialKey,
			)
			if err != nil {
				return fmt.Errorf("%w: failed to save apartments: %v", outgoingport.ErrDatabaseAccess, err)
			}

		case valueobject.HouseAttributes:
			_, err = tx.Exec(ctx, `
				INSERT INTO houses (
					property_id, area_total, area_living, area_kitchen, area_plot,
					rooms, building_floors, year_built, completion_percent,
					has_electricity, has_hot_water,
					wall_material_id, house_type_id, roof_material_id, water_type_id,
					heating_type_id, sewage_type_id, gas_type_id, land_rights_id,
					repair_type_id, bathroom_type_id
				) VALUES (
					$1, $2, $3, $4, $5, 
					$6, $7, $8, $9, 
					$10, $11,
					(SELECT id FROM dict_wall_materials WHERE sys_name = $12),
					(SELECT id FROM dict_house_types WHERE sys_name = $13),
					(SELECT id FROM dict_roof_materials WHERE sys_name = $14),
					(SELECT id FROM dict_water_types WHERE sys_name = $15),
					(SELECT id FROM dict_heating_types WHERE sys_name = $16),
					(SELECT id FROM dict_sewage_types WHERE sys_name = $17),
					(SELECT id FROM dict_gas_types WHERE sys_name = $18),
					(SELECT id FROM dict_land_rights WHERE sys_name = $19),
					(SELECT id FROM dict_repair_types WHERE sys_name = $20),
					(SELECT id FROM dict_bathroom_types WHERE sys_name = $21)
				)
				ON CONFLICT (property_id) DO UPDATE SET 
					area_total = EXCLUDED.area_total, area_living = EXCLUDED.area_living,
					area_kitchen = EXCLUDED.area_kitchen, area_plot = EXCLUDED.area_plot,
					rooms = EXCLUDED.rooms, building_floors = EXCLUDED.building_floors,
					year_built = EXCLUDED.year_built, completion_percent = EXCLUDED.completion_percent,
					has_electricity = EXCLUDED.has_electricity, has_hot_water = EXCLUDED.has_hot_water,
					wall_material_id = EXCLUDED.wall_material_id, house_type_id = EXCLUDED.house_type_id,
					roof_material_id = EXCLUDED.roof_material_id, water_type_id = EXCLUDED.water_type_id,
					heating_type_id = EXCLUDED.heating_type_id, sewage_type_id = EXCLUDED.sewage_type_id,
					gas_type_id = EXCLUDED.gas_type_id, land_rights_id = EXCLUDED.land_rights_id,
					repair_type_id = EXCLUDED.repair_type_id, bathroom_type_id = EXCLUDED.bathroom_type_id
				`,
				pub.ID, attr.AreaTotal, attr.AreaLiving, attr.AreaKitchen, attr.AreaPlot,
				attr.Rooms, attr.BuildingFloors, attr.YearBuilt, attr.CompletionPercent,
				attr.HasElectricity, attr.HasHotWater,
				attr.WallMaterialKey, attr.HouseTypeKey, attr.RoofMaterialKey, attr.WaterTypeKey,
				attr.HeatingTypeKey, attr.SewageTypeKey, attr.GasTypeKey, attr.LandRightsKey,
				attr.RepairTypeKey, attr.BathroomTypeKey,
			)

			if err != nil {
				return fmt.Errorf("%w: failed to save houses: %v", outgoingport.ErrDatabaseAccess, err)
			}

		case valueobject.CommercialAttributes:
			_, err = tx.Exec(ctx, `
				INSERT INTO commercials (
					property_id, area_total_min, area_total_max, floor, building_floors,
					rooms_min, rooms_max, provides_legal_address, 
					has_water, has_heating, has_electricity, has_sewage,
					commercial_type_id, repair_type_id
				) VALUES (
					$1, $2, $3, $4, $5, 
					$6, $7, $8, 
					$9, $10, $11, $12,
					(SELECT id FROM dict_commercial_types WHERE sys_name = $13),
					(SELECT id FROM dict_repair_types WHERE sys_name = $14)
				)
				ON CONFLICT (property_id) DO UPDATE SET 
					area_total_min = EXCLUDED.area_total_min, 
					area_total_max = EXCLUDED.area_total_max,
					floor = EXCLUDED.floor, 
					building_floors = EXCLUDED.building_floors,
					rooms_min = EXCLUDED.rooms_min, 
					rooms_max = EXCLUDED.rooms_max,
					provides_legal_address = EXCLUDED.provides_legal_address,
					has_water = EXCLUDED.has_water, 
					has_heating = EXCLUDED.has_heating,
					has_electricity = EXCLUDED.has_electricity, 
					has_sewage = EXCLUDED.has_sewage,
					commercial_type_id = EXCLUDED.commercial_type_id,
					repair_type_id = EXCLUDED.repair_type_id
				`,
				pub.ID, attr.AreaTotalMin, attr.AreaTotalMax, attr.Floor, attr.BuildingFloors,
				attr.RoomsMin, attr.RoomsMax, attr.ProvidesLegalAddress,
				attr.HasWater, attr.HasHeating, attr.HasElectricity, attr.HasSewage,
				attr.CommercialTypeKey, attr.RepairTypeKey,
			)

			if err != nil {
				return fmt.Errorf("%w: failed to save commercial: %v", outgoingport.ErrDatabaseAccess, err)
			}

		case valueobject.GarageAttributes:
			_, err = tx.Exec(ctx, `
				INSERT INTO garages_and_parkings (
					property_id, area_total_min, area_total_max, 
					has_electricity, has_water,
					garage_type_id, parking_type_id, wall_material_id, heating_type_id
				) VALUES (
					$1, $2, $3, 
					$4, $5,
					(SELECT id FROM dict_garage_types WHERE sys_name = $6),
					(SELECT id FROM dict_parking_types WHERE sys_name = $7),
					(SELECT id FROM dict_wall_materials WHERE sys_name = $8),
					(SELECT id FROM dict_heating_types WHERE sys_name = $9)
				)
				ON CONFLICT (property_id) DO UPDATE SET 
					area_total_min = EXCLUDED.area_total_min, 
					area_total_max = EXCLUDED.area_total_max,
					has_electricity = EXCLUDED.has_electricity, 
					has_water = EXCLUDED.has_water,
					garage_type_id = EXCLUDED.garage_type_id,
					parking_type_id = EXCLUDED.parking_type_id,
					wall_material_id = EXCLUDED.wall_material_id,
					heating_type_id = EXCLUDED.heating_type_id
				`,
				pub.ID, attr.AreaTotalMin, attr.AreaTotalMax,
				attr.HasElectricity, attr.HasWater,
				attr.GarageTypeKey, attr.ParkingTypeKey, attr.WallMaterialKey, attr.HeatingTypeKey,	
			)

			if err != nil {
				return fmt.Errorf("%w: failed to save garage_and_parking: %v", outgoingport.ErrDatabaseAccess, err)
			}

		case valueobject.PlotAttributes:
			_, err = tx.Exec(ctx, `
				INSERT INTO plots (
					property_id, area_plot, has_electricity,
					water_type_id, gas_type_id, sewage_type_id, land_rights_id
				) VALUES (
					$1, $2, $3,
					(SELECT id FROM dict_water_types WHERE sys_name = $4),
					(SELECT id FROM dict_gas_types WHERE sys_name = $5),
					(SELECT id FROM dict_sewage_types WHERE sys_name = $6),
					(SELECT id FROM dict_land_rights WHERE sys_name = $7)
				)
				ON CONFLICT (property_id) DO UPDATE SET 
					area_plot = EXCLUDED.area_plot,
					has_electricity = EXCLUDED.has_electricity,
					water_type_id = EXCLUDED.water_type_id,
					gas_type_id = EXCLUDED.gas_type_id,
					sewage_type_id = EXCLUDED.sewage_type_id,
					land_rights_id = EXCLUDED.land_rights_id
				`,
				pub.ID, attr.AreaPlot, attr.HasElectricity,
				attr.WaterTypeKey, attr.GasTypeKey, attr.SewageTypeKey, attr.LandRightsKey,
			)

			if err != nil {
				return fmt.Errorf("%w: failed to save plot: %v", outgoingport.ErrDatabaseAccess, err)
			}

		case valueobject.RoomAttributes:
			_, err = tx.Exec(ctx, `
				INSERT INTO rooms (
					property_id, area_flat, area_kitchen, rooms_total,
					area_room, rooms_offered, flat_share,
					floor, building_floors, year_built, is_new_build, has_furniture,
					repair_type_id, bathroom_type_id, balcony_type_id, wall_material_id
				) VALUES (
					$1, $2, $3, $4, 
					$5, $6, $7, 
					$8, $9, $10, $11, $12,
					(SELECT id FROM dict_repair_types WHERE sys_name = $13),
					(SELECT id FROM dict_bathroom_types WHERE sys_name = $14),
					(SELECT id FROM dict_balcony_types WHERE sys_name = $15),
					(SELECT id FROM dict_wall_materials WHERE sys_name = $16)
				)
				ON CONFLICT (property_id) DO UPDATE SET 
					area_flat = EXCLUDED.area_flat, area_kitchen = EXCLUDED.area_kitchen, 
					rooms_total = EXCLUDED.rooms_total, area_room = EXCLUDED.area_room, 
					rooms_offered = EXCLUDED.rooms_offered, flat_share = EXCLUDED.flat_share,
					floor = EXCLUDED.floor, building_floors = EXCLUDED.building_floors, 
					year_built = EXCLUDED.year_built, is_new_build = EXCLUDED.is_new_build, 
					has_furniture = EXCLUDED.has_furniture,
					repair_type_id = EXCLUDED.repair_type_id, bathroom_type_id = EXCLUDED.bathroom_type_id, 
					balcony_type_id = EXCLUDED.balcony_type_id, wall_material_id = EXCLUDED.wall_material_id
				`,
				pub.ID, attr.AreaFlat, attr.AreaKitchen, attr.RoomsTotal,
				attr.AreaRoom, attr.RoomsOffered, attr.FlatShare,
				attr.Floor, attr.BuildingFloors, attr.YearBuilt, attr.IsNewBuild, attr.HasFurniture,
				attr.RepairTypeKey, attr.BathroomTypeKey, attr.BalconyTypeKey, attr.WallMaterialKey,
			)

			if err != nil {
				return fmt.Errorf("%w: failed to save room: %v", outgoingport.ErrDatabaseAccess, err)
			}

		case valueobject.NewBuildingAttributes:
			_, err = tx.Exec(ctx, `
				INSERT INTO new_buildings (
					property_id, developer_name, is_completed, 
					deadline_quarter, deadline_year, 
					floors_min, floors_max, is_share_participation,
					wall_material_id
				) VALUES (
					$1, $2, $3, $4, $5, $6, $7, $8,
					(SELECT id FROM dict_wall_materials WHERE sys_name = $9)
				)
				ON CONFLICT (property_id) DO UPDATE SET 
					developer_name = EXCLUDED.developer_name, 
					is_completed = EXCLUDED.is_completed,
					deadline_quarter = EXCLUDED.deadline_quarter, 
					deadline_year = EXCLUDED.deadline_year,
					floors_min = EXCLUDED.floors_min, 
					floors_max = EXCLUDED.floors_max,
					is_share_participation = EXCLUDED.is_share_participation,
					wall_material_id = EXCLUDED.wall_material_id
				`,
				pub.ID, attr.DeveloperName, attr.IsCompleted,
				attr.DeadlineQuarter, attr.DeadlineYear,
				attr.FloorsMin, attr.FloorsMax, attr.IsShareParticipation,
				attr.WallMaterialKey,
			)

			if err != nil {
				return fmt.Errorf("%w: failed to save new_building: %v", outgoingport.ErrDatabaseAccess, err)
			}

		case valueobject.HotelAttributes:
			_, err = tx.Exec(ctx, `
				INSERT INTO hotels (
					property_id, check_in_time, check_out_time, 
					rooms_count, max_capacity, 
					has_parking, has_pool, has_sauna,
					hotel_type_id
				) VALUES (
					$1, $2, $3, $4, $5, $6, $7, $8,
					(SELECT id FROM dict_hotel_types WHERE sys_name = $9)
				)
				ON CONFLICT (property_id) DO UPDATE SET 
					check_in_time = EXCLUDED.check_in_time, 
					check_out_time = EXCLUDED.check_out_time,
					rooms_count = EXCLUDED.rooms_count, 
					max_capacity = EXCLUDED.max_capacity,
					has_parking = EXCLUDED.has_parking, 
					has_pool = EXCLUDED.has_pool, 
					has_sauna = EXCLUDED.has_sauna,
					hotel_type_id = EXCLUDED.hotel_type_id
				`,
				pub.ID, attr.CheckInTime, attr.CheckOutTime,
				attr.RoomsCount, attr.MaxCapacity,
				attr.HasParking, attr.HasPool, attr.HasSauna,
				attr.HotelTypeKey,
			)

			if err != nil {
				return fmt.Errorf("%w: failed to save hotel: %v", outgoingport.ErrDatabaseAccess, err)
			}

		}
	}

	// Если всё прошло успешно, фиксируем именно этот кластер!
	return tx.Commit(ctx)
}
