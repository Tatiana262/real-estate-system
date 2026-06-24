from typing import Optional

from app.domain.mappers.dicts import COMMERCIAL_TYPE_MAP, REPAIR_MAP


class CommercialMapper:
    @classmethod
    def normalize_commercial_type(cls, raw_value: Optional[str]) -> Optional[str]:
        if not raw_value:
            return None

        clean_val = str(raw_value).strip().lower()

        # Обработка сложных типов с Realt ("офис+склад", "квартира+офис")
        primary_type = clean_val.split("+")[0].strip()
        if primary_type == "квартира":  # Если "квартира+офис", берем второе слово
            parts = clean_val.split("+")
            if len(parts) > 1:
                primary_type = parts[1].strip()

        # Ищем совпадение
        for ru_key, en_key in COMMERCIAL_TYPE_MAP.items():
            if ru_key in primary_type:
                return en_key

        return "other"

    @classmethod
    def normalize_repair(cls, raw_value: Optional[str]) -> Optional[str]:
        if not raw_value:
            return None

        clean_val = raw_value.strip().lower()
        if not clean_val:
            return None

        # 2. Ищем точное совпадение в ключах словаря
        if clean_val in REPAIR_MAP:
            return REPAIR_MAP[clean_val]

        # 3. Ищем частичное вхождение (начиная с самых длинных ключей)
        # (Это защитит нас от наложений фраз)
        sorted_keys = sorted(REPAIR_MAP.keys(), key=len, reverse=True)
        for ru_key in sorted_keys:
            if ru_key in clean_val:
                return REPAIR_MAP[ru_key]

        return "other"
