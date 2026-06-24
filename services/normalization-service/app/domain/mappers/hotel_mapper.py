from typing import Any


class HotelMapper:
    _HOTEL_TYPE_MAP = {
        "хостел": "hostel",
        "апарт": "apart_hotel",
        "apart": "apart_hotel",
        "гостевой дом": "guest_house",
        "маёнтак": "guest_house",
        "усадьба": "guest_house",
        "гостиница": "hotel",
        "отель": "hotel",
        "hotel": "hotel",
    }

    @classmethod
    def normalize_hotel_type(cls, subject_kufar: Any, prop_type_realt: Any) -> str:
        text_to_search = f"{subject_kufar} {prop_type_realt}".lower()

        for key, en_val in cls._HOTEL_TYPE_MAP.items():
            if key in text_to_search:
                return en_val

        return "other"

    @classmethod
    def extract_rooms_and_min_price(cls, payload: dict[str, Any]) -> list[dict[str, Any]]:
        """
        Извлекает список комнат и находит минимальную цену среди них.
        """
        raw_rooms = payload.get("rooms_info")

        if not isinstance(raw_rooms, list) or len(raw_rooms) == 0:
            return []

        clean_rooms = []


        for room in raw_rooms:
            if not isinstance(room, dict):
                continue

            # 1. Пытаемся найти цену (Kufar прячет ее в rates)
            room_price = None
            rates = room.get("rates", [])
            if isinstance(rates, list) and len(rates) > 0:
                first_rate = rates[0]
                if isinstance(first_rate, dict):
                    room_price = first_rate.get("price")


            # 2. Формируем чистый объект комнаты для фронтенда
            clean_room = {
                "name": room.get("name") or room.get("description", "Номер"),
                "area_total": room.get("area_total"),
                "adult_beds": room.get("adult_beds_amount"),
                "child_beds": room.get("child_without_beds_amount"),
                "total_capacity": room.get("total_placements_amount"),
                "price_byn": room_price,
                "improvements": room.get("improvements", []),
                "images": cls._clean_images(room.get("images", [])),
            }

            # Убираем пустые поля
            clean_rooms.append({k: v for k, v in clean_room.items() if v is not None and v != []})

        return clean_rooms

    @classmethod
    def _clean_images(cls, raw_images: list[Any]) -> list[str]:
        if not isinstance(raw_images, list):
            return []
        return [
            img
            for img in raw_images
            if isinstance(img, str)
            and not any(ext in img.lower() for ext in [".mp4", ".webm", "youtube", "youtu.be", "vimeo"])
        ]
