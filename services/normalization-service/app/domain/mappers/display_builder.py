from typing import Any

from app.domain.mappers.general_mapper import GeneralMapper
from app.domain.mappers.hotel_mapper import HotelMapper

from .features_extractor import FeaturesExtractor
from .metro_mapper import MetroMapper
from .seller_mapper import SellerMapper


class DisplayPayloadBuilder:
    @classmethod
    def build(cls, raw_data: dict[str, Any]) -> dict[str, Any]:

        raw_images = raw_data.get("images") or []
        images = [
            img
            for img in raw_images
            if isinstance(img, str)
            and not any(ext in img.lower() for ext in [".mp4", ".webm", "youtube", "youtu.be", "vimeo"])
        ]

        display_data = {
            "title": raw_data.get("title"),
            "description": raw_data.get("description"),
            "headline": raw_data.get("headline"),
            "address": raw_data.get("address"),
            "images": images,
            "price_per_square_meter": GeneralMapper.extract_m2_price(raw_data, "usd"),
            "seller": SellerMapper.build_seller_profile(raw_data),
            "metro_stations": MetroMapper.extract_metro_stations(raw_data),
            "features": FeaturesExtractor.extract(raw_data),
        }

        if "rooms_info" in raw_data:
            rooms_list = HotelMapper.extract_rooms_and_min_price(raw_data)
            if rooms_list:
                display_data["hotel_rooms"] = rooms_list

        return {k: v for k, v in display_data.items() if v not in (None, "", [])}
