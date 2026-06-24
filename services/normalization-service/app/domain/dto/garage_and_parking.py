from typing import Any, Optional

from pydantic import BaseModel

from app.domain.mappers.garage_and_parking_mapper import GarageAndParkingMapper
from app.domain.mappers.house_mapper import HouseMapper


class PropertyGarageDTO(BaseModel):
    property_id: str

    area_total_min: Optional[float] = None
    area_total_max: Optional[float] = None

    has_electricity: Optional[bool] = None
    has_water: Optional[bool] = None

    garage_type_key: Optional[str] = None
    parking_type_key: Optional[str] = None
    wall_material_key: Optional[str] = None
    heating_type_key: Optional[str] = None

    @classmethod
    def from_raw_payload(cls, property_id: str, payload: dict[str, Any]) -> "PropertyGarageDTO":

        def _parse_bool(key: str) -> Optional[bool]:
            val = payload.get(key)
            if val is not None:
                return str(val).lower() not in ["нет", "отсутствует", "false"]
            return None

        area_min = payload.get("area_min") or payload.get("area_total")
        area_max = payload.get("area_max") or payload.get("area_total")

        return cls(
            property_id=property_id,
            area_total_min=area_min,
            area_total_max=area_max,
            has_electricity=HouseMapper.normalize_electricity(payload.get("electricity")),
            has_water=_parse_bool("water"),
            garage_type_key=GarageAndParkingMapper.normalize_garage_type(
                payload.get("garage_type") or payload.get("property_type")
            ),
            parking_type_key=GarageAndParkingMapper.normalize_parking_type(payload.get("parking_type")),
            wall_material_key=HouseMapper.normalize_wall_material(payload.get("wall_material")),
            heating_type_key=HouseMapper.normalize_heating(payload.get("heating")),
        )
