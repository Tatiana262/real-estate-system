from typing import Any, Optional

from pydantic import BaseModel

from app.domain.mappers.apartment_mapper import ApartmentMapper
from app.domain.mappers.new_building_mapper import NewBuildingMapper


class PropertyNewBuildingDTO(BaseModel):
    property_id: str

    developer_name: Optional[str] = None

    is_completed: bool = False
    deadline_quarter: Optional[int] = None
    deadline_year: Optional[int] = None

    floors_min: Optional[int] = None
    floors_max: Optional[int] = None

    is_share_participation: bool = False

    wall_material_key: Optional[str] = None

    @classmethod
    def from_raw_payload(cls, property_id: str, payload: dict[str, Any]) -> "PropertyNewBuildingDTO":

        is_completed = bool(payload.get("available_already") or False)
        quarter = payload.get("available_quarter")
        year = payload.get("available_year")

        # Если их нет (значит, это Kufar) - парсим из строки deadline
        if payload.get("deadline"):
            k_completed, k_quarter, k_year = NewBuildingMapper.parse_kufar_deadline(payload.get("deadline"))
            is_completed = is_completed or k_completed
            quarter = quarter or k_quarter
            year = year or k_year

        # --- Парсинг Этажности ---
        # Сначала пробуем взять с Realt
        floors_min = payload.get("floors_min")
        floors_max = payload.get("floors_max")

        # Если их нет - парсим из массива Kufar (floor_options)
        if floors_min is None and floors_max is None:
            f_min, f_max = NewBuildingMapper.parse_kufar_floors_range(payload.get("floor_options"))
            floors_min = f_min
            floors_max = f_max

        # --- Застройщик ---
        dev_name = (
            payload.get("builder")  # Kufar
            or (payload.get("estate_dev") or {}).get("officialTitle")  # Realt
            or (payload.get("estate_dev") or {}).get("title")  # Realt
        )

        is_share = False
        kufar_share = payload.get("share_participation")
        realt_terms = str(payload.get("terms", "")).strip().lower()

        if kufar_share is not None:
            is_share = bool(kufar_share)
        elif "долевое" in realt_terms:
            is_share = True

        return cls(
            property_id=property_id,
            developer_name=str(dev_name).strip() if dev_name else None,
            is_completed=is_completed,
            deadline_quarter=quarter,
            deadline_year=year,
            floors_min=floors_min,
            floors_max=floors_max,
            is_share_participation=is_share,
            wall_material_key=ApartmentMapper.normalize_wall_material(
                payload.get("wall_material") or payload.get("house_wall_material")
            ),
        )
