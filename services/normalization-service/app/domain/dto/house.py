from typing import Any, Optional

from pydantic import BaseModel

from app.domain.mappers.house_mapper import HouseMapper


class PropertyHouseDTO(BaseModel):
    property_id: str  # Будет заполняться ID из general_properties

    # Площади
    area_total: float | None
    area_living: float | None
    area_kitchen: float | None
    area_plot: float | None

    # Числовые параметры
    rooms: int | None
    building_floors: int | None
    year_built: int | None
    completion_percent: int | None

    has_electricity: bool | None = False
    has_hot_water: bool | None = False

    # Справочники (Вместо INT мы храним строковые ключи,
    # репозиторий сам поменяет их на INT при записи в БД)
    house_type_key: Optional[str] = None
    wall_material_key: Optional[str] = None
    roof_material_key: Optional[str] = None
    water_type_key: Optional[str] = None
    heating_type_key: Optional[str] = None
    sewage_type_key: Optional[str] = None
    gas_type_key: Optional[str] = None
    land_rights_key: Optional[str] = None

    repair_type_key: Optional[str] = None
    bathroom_type_key: Optional[str] = None

    @classmethod
    def from_raw_payload(cls, property_id: str, payload: dict[str, Any]) -> "PropertyHouseDTO":

        rooms = payload.get("rooms") or payload.get("house_rent_rooms")
        building_floors = payload.get("house_building_floors") or payload.get("building_floors")

        has_electricity = HouseMapper.normalize_electricity(payload.get("electricity"))
        has_hot_water = HouseMapper.determine_hot_water(payload.get("water"), payload.get("re_hot_water"))

        house_type_key = HouseMapper.normalize_house_type(
            payload.get("house_type_for_sell") or payload.get("house_type_for_rent") or payload.get("property_type")
        )
        wall_material_key = HouseMapper.normalize_wall_material(payload.get("wall_material"))
        roof_material_key = HouseMapper.normalize_roof(payload.get("roof_material"))
        water_type_key = HouseMapper.normalize_water_source(payload.get("water"))
        heating_type_key = HouseMapper.normalize_heating(payload.get("heating"))
        sewage_type_key = HouseMapper.normalize_sewage(payload.get("sewage"))
        gas_type_key = HouseMapper.normalize_gas(payload.get("house_gas") or payload.get("gas"))
        land_rights_key = HouseMapper.normalize_land_rights(
            payload.get("re_property_rights") or payload.get("privatization")
        )

        repair_key = HouseMapper.normalize_repair(payload.get("repair_state"))
        bathroom_key = HouseMapper.normalize_bathroom(
            count_with_toilet=payload.get("count_bathroom_with_toilet"),
            count_without_toilet=payload.get("count_bathroom_without_toilet"),
        )

        return cls(
            property_id=property_id,
            area_total=payload.get("area_total"),
            area_living=payload.get("area_living"),
            area_kitchen=payload.get("area_kitchen"),
            area_plot=payload.get("area_plot"),
            year_built=payload.get("year_built"),
            completion_percent=payload.get("completion_percent"),
            rooms=rooms,
            building_floors=building_floors,
            has_electricity=has_electricity,
            has_hot_water=has_hot_water,
            house_type_key=house_type_key,
            wall_material_key=wall_material_key,
            roof_material_key=roof_material_key,
            water_type_key=water_type_key,
            heating_type_key=heating_type_key,
            sewage_type_key=sewage_type_key,
            gas_type_key=gas_type_key,
            land_rights_key=land_rights_key,
            repair_type_key=repair_key,
            bathroom_type_key=bathroom_key,
        )
