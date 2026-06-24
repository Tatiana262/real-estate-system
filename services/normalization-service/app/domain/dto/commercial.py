from typing import Any, Optional

from pydantic import BaseModel

from app.domain.mappers.commercial_mapper import CommercialMapper


class PropertyCommercialDTO(BaseModel):
    property_id: str

    # Площади
    area_total_min: Optional[float] = None
    area_total_max: Optional[float] = None

    # Комнаты
    rooms_min: Optional[int] = None
    rooms_max: Optional[int] = None

    # Этажи
    floor: Optional[int] = None
    building_floors: Optional[int] = None

    # Юр. адрес
    provides_legal_address: Optional[bool] = None

    # Коммуникации
    has_water: Optional[bool] = None
    has_heating: Optional[bool] = None
    has_electricity: Optional[bool] = None
    has_sewage: Optional[bool] = None

    # Справочники
    commercial_type_key: Optional[str] = None
    repair_type_key: Optional[str] = None

    @classmethod
    def from_raw_payload(cls, property_id: str, payload: dict[str, Any]) -> "PropertyCommercialDTO":

        # --- Коммуникации (Вытаскиваем в том числе из массива improvements) ---
        improvements = payload.get("improvements", [])
        if isinstance(improvements, str):
            improvements = [improvements]
        impr_text = str(improvements).lower()

        def _check_comm(key: str, words: list[str]) -> Optional[bool]:
            val = payload.get(key)
            if val is not None:
                return str(val).lower() not in ["нет", "отсутствует", "false"]
            # Если явного ключа нет, ищем в массиве удобств
            if any(w in impr_text for w in words):
                return True
            return None

        # --- Разбираем комнаты (Kufar: 1 значение, Realt: min/max) ---
        rooms_min = payload.get("commercial_rooms_min") or payload.get("commercial_rooms")
        rooms_max = payload.get("commercial_rooms_max") or payload.get("commercial_rooms")

        # --- Разбираем площади ---
        area_min = payload.get("area_min") or payload.get("area_total")
        area_max = payload.get("area_max") or payload.get("area_total")

        return cls(
            property_id=property_id,
            area_total_min=area_min,
            area_total_max=area_max,
            rooms_min=rooms_min,
            rooms_max=rooms_max,
            floor=payload.get("floor"),
            building_floors=payload.get("building_floors"),
            provides_legal_address=payload.get("provides_legal_address") or payload.get("commercial_legal_address"),
            has_water=_check_comm("water", ["вода"]),
            has_heating=_check_comm("heating", ["отопление"]),
            has_sewage=_check_comm("sewage", ["сан. узел", "санузел", "канализация"]),
            has_electricity=_check_comm("electricity", ["свет", "электричество"]),
            commercial_type_key=CommercialMapper.normalize_commercial_type(payload.get("property_type")),
            repair_type_key=CommercialMapper.normalize_repair(payload.get("repair_state") or payload.get("repair")),
        )
