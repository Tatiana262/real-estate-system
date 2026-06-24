import uuid
from datetime import datetime
from typing import Any

from pydantic import BaseModel

from app.domain.entities import AdToNormalize
from app.domain.exceptions import DomainError
from app.domain.mappers.display_builder import DisplayPayloadBuilder
from app.domain.mappers.general_mapper import GeneralMapper


class GeneralPropertyDTO(BaseModel):
    """
    DTO, отражающий структуру таблицы general_properties в PostgreSQL.
    """

    id: str

    source: str
    source_ad_id: str
    ad_link: str
    status: str
    category: str
    deal_type: str

    price_usd: float | None
    price_byn: float | None
    # is_per_square_meter: bool | None
    price_type: str
    currency: str | None

    longitude: float
    latitude: float

    source_listed_at: datetime | None
    parsed_at: datetime

    seller_type: str
    seller_name: str | None = None

    raw_payload: dict[str, Any]
    embedding: list[float] | None = None

    @classmethod
    def from_raw_payload(cls, payload: dict[str, Any], ad: AdToNormalize) -> "GeneralPropertyDTO":
        """
        Сборка DTO из сырого JSON.
        """

        # --- Извлечение цен ---
        price_byn_raw, price_type_enum = GeneralMapper.extract_price(payload, "byn", ad.category, ad.source)
        price_byn = price_byn_raw or 0.0
        price_usd_raw, price_type_enum = GeneralMapper.extract_price(payload, "usd", ad.category, ad.source)
        price_usd = price_usd_raw or 0.0

        currency = GeneralMapper.extract_currency(payload)

        coords = payload.get("coordinates")
        lon, lat = 0.0, 0.0
        if isinstance(coords, list) and len(coords) == 2:
            try:
                lon, lat = float(coords[0]), float(coords[1])
            except (ValueError, TypeError) as err:
                raise DomainError("Invalid coordinates") from err

        list_time = payload.get("updated_at")

        display_payload = DisplayPayloadBuilder.build(payload)
        seller_dict = display_payload.get("seller", {})

        return cls(
            id=str(uuid.uuid4()),
            source=ad.source,
            source_ad_id=ad.ad_id,
            ad_link=payload.get("ad_link", ""),
            status=ad.status,
            category=ad.category,
            deal_type=payload.get("deal_type", ""),
            price_byn=price_byn,
            price_usd=price_usd,
            currency=currency,
            price_type=price_type_enum.value,
            longitude=lon,
            latitude=lat,
            parsed_at=ad.parsed_at,
            source_listed_at=list_time,
            seller_type=seller_dict.get("type"),
            seller_name=seller_dict.get("name"),
            raw_payload=display_payload,
        )
