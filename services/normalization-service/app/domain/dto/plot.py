from typing import Any, Optional

from pydantic import BaseModel

from app.domain.mappers.house_mapper import HouseMapper


class PropertyPlotDTO(BaseModel):
    property_id: str

    area_plot: float | None
    has_electricity: Optional[bool] = None

    # Справочники (строковые ключи)
    water_type_key: Optional[str] = None
    gas_type_key: Optional[str] = None
    sewage_type_key: Optional[str] = None
    land_rights_key: Optional[str] = None

    @classmethod
    def from_raw_payload(cls, property_id: str, payload: dict[str, Any]) -> "PropertyPlotDTO":

        return cls(
            property_id=property_id,
            area_plot=payload.get("area_plot"),
            has_electricity=HouseMapper.normalize_electricity(payload.get("electricity")),
            water_type_key=HouseMapper.normalize_water_source(payload.get("water")),
            gas_type_key=HouseMapper.normalize_gas(payload.get("gas")),
            sewage_type_key=HouseMapper.normalize_sewage(payload.get("sewage")),
            land_rights_key=HouseMapper.normalize_land_rights(
                payload.get("privatization") or payload.get("re_property_rights")
            ),
        )
