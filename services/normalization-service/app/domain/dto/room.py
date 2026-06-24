from typing import Any, Optional

from pydantic import BaseModel

from app.domain.mappers.apartment_mapper import ApartmentMapper  # Для стен/ремонта/санузлов
from app.domain.mappers.room_mapper import RoomMapper


class PropertyRoomDTO(BaseModel):
    property_id: str

    # Площади
    area_flat: Optional[float] = None
    area_room: Optional[float] = None
    area_kitchen: Optional[float] = None

    # Комнатность
    rooms_total: Optional[int] = None
    rooms_offered: Optional[int] = None
    flat_share: Optional[float] = None  # Наша доля (0.0 - 1.0)

    floor: Optional[int] = None
    building_floors: Optional[int] = None
    year_built: Optional[int] = None

    is_new_build: bool = False
    has_furniture: bool = False

    # Справочники
    repair_type_key: Optional[str] = None
    bathroom_type_key: Optional[str] = None
    balcony_type_key: Optional[str] = None
    wall_material_key: Optional[str] = None

    @classmethod
    def from_raw_payload(cls, property_id: str, payload: dict[str, Any]) -> "PropertyRoomDTO":

        # Общая комнатность квартиры
        rooms_total = payload.get("rooms_total") or payload.get("rooms")
        # Сколько комнат предлагается
        rooms_offered = payload.get("rooms_rented") or payload.get("separate_rooms")

        # Доля собственности (Kufar: portion_text, Realt: portion)
        raw_portion = payload.get("portion_text") or payload.get("portion")

        # Мебель
        has_furniture = False
        is_furn = payload.get("is_furniture") or payload.get("has_furniture")
        if is_furn is not None:
            has_furniture = str(is_furn).lower() in ["есть", "true", "да"]

        return cls(
            property_id=property_id,
            area_flat=payload.get("area_total"),
            area_room=payload.get("area_living"),
            area_kitchen=payload.get("area_kitchen"),
            rooms_total=rooms_total,
            rooms_offered=rooms_offered,
            flat_share=RoomMapper.parse_flat_share(raw_portion),
            floor=payload.get("floor"),
            building_floors=payload.get("building_floors"),
            year_built=payload.get("year_built"),
            is_new_build=bool(payload.get("flat_new_building") or payload.get("is_new_build") or False),
            has_furniture=has_furniture,
            repair_type_key=ApartmentMapper.normalize_repair(payload.get("repair") or payload.get("repair_state")),
            bathroom_type_key=ApartmentMapper.normalize_bathroom(
                raw_bathroom_type=payload.get("bathroom_type"),
                count_with_toilet=payload.get("count_bathroom_with_toilet"),
                count_without_toilet=payload.get("count_bathroom_without_toilet"),
            ),
            balcony_type_key=ApartmentMapper.normalize_balcony(
                payload.get("is_balcony") or payload.get("balcony_type")
            ),
            wall_material_key=ApartmentMapper.normalize_wall_material(
                payload.get("wall_material") or payload.get("house_wall_material")
            ),
        )
