from typing import Any, Optional

from pydantic import BaseModel

from app.domain.mappers.hotel_mapper import HotelMapper


class PropertyHotelDTO(BaseModel):
    property_id: str

    check_in_time: Optional[str] = None
    check_out_time: Optional[str] = None

    rooms_count: Optional[int] = None
    max_capacity: Optional[int] = None

    has_parking: Optional[bool] = None
    has_pool: Optional[bool] = None
    has_sauna: Optional[bool] = None

    hotel_type_key: str = "other"

    @classmethod
    def from_raw_payload(cls, property_id: str, payload: dict[str, Any]) -> "PropertyHotelDTO":

        rooms_count = None
        rooms_info = payload.get("rooms_info")
        if isinstance(rooms_info, list):
            rooms_count = len(rooms_info)

        has_pool = False
        has_sauna = False
        infra = payload.get("infrastructure")
        if infra and isinstance(infra, list):
            clean_infra = [str(item).strip().lower() for item in infra]
            has_pool = any("бассейн" in item for item in clean_infra)
            has_sauna = any("баня" in item or "сауна" in item for item in clean_infra)

        has_parking = payload.get("has_parking_place")
        if has_parking is not None:
            has_parking = bool(has_parking)

        check_in = payload.get("checkIn_time")
        check_out = payload.get("checkOut_time")

        capacity = payload.get("max_capacity")

        hotel_type = HotelMapper.normalize_hotel_type(
            subject_kufar=payload.get("subject"), prop_type_realt=payload.get("property_type")
        )

        return cls(
            property_id=property_id,
            check_in_time=check_in,
            check_out_time=check_out,
            rooms_count=rooms_count,
            max_capacity=capacity,
            has_parking=has_parking,
            has_pool=has_pool,
            has_sauna=has_sauna,
            hotel_type_key=hotel_type,
        )
