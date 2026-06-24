from typing import Optional

from app.domain.mappers.dicts import GARAGE_TYPE_MAP, PARKING_TYPE_MAP


class GarageAndParkingMapper:
    @classmethod
    def normalize_garage_type(cls, raw_value: Optional[str]) -> Optional[str]:
        if not raw_value:
            return None

        clean_val = raw_value.strip().lower()
        if not clean_val:
            return None

        # 2. Ищем точное совпадение в ключах словаря
        if clean_val in GARAGE_TYPE_MAP:
            return GARAGE_TYPE_MAP[clean_val]

        # 3. Ищем частичное вхождение (начиная с самых длинных ключей)
        # (Это защитит нас от наложений фраз)
        sorted_keys = sorted(GARAGE_TYPE_MAP.keys(), key=len, reverse=True)
        for ru_key in sorted_keys:
            if ru_key in clean_val:
                return GARAGE_TYPE_MAP[ru_key]

        return "other"

    @classmethod
    def normalize_parking_type(cls, raw_value: Optional[str]) -> Optional[str]:
        if not raw_value:
            return None

        clean_val = raw_value.strip().lower()
        if not clean_val:
            return None

        # 2. Ищем точное совпадение в ключах словаря
        if clean_val in PARKING_TYPE_MAP:
            return PARKING_TYPE_MAP[clean_val]

        # 3. Ищем частичное вхождение (начиная с самых длинных ключей)
        # (Это защитит нас от наложений фраз)
        sorted_keys = sorted(PARKING_TYPE_MAP.keys(), key=len, reverse=True)
        for ru_key in sorted_keys:
            if ru_key in clean_val:
                return PARKING_TYPE_MAP[ru_key]

        return "other"
