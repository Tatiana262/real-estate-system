from typing import Optional, cast

from app.domain.mappers.dicts import (
    GAS_MAP,
    HEATING_MAP,
    HOUSE_TYPE_MAP,
    LAND_RIGHTS_MAP,
    REPAIR_MAP,
    ROOF_MAP,
    SEWAGE_MAP,
    WALL_MATERIAL_MAP,
    WATER_MAP,
)


class HouseMapper:
    @classmethod
    def normalize_wall_material(cls, raw_value: str | None) -> Optional[str]:
        """
        Нормализует материал стен для квартир и домов.
        Возвращает 'other', если значение было, но не подошло ни под один шаблон.
        """
        # 1. Если данных нет вообще (в источнике пусто) - оставляем NULL
        if not raw_value:
            return None

        clean_val = raw_value.strip().lower()
        if not clean_val or clean_val == "nan":
            return None

        # 2. Ищем точное совпадение в ключах словаря
        if clean_val in WALL_MATERIAL_MAP:
            return cast(Optional[str], WALL_MATERIAL_MAP[clean_val])

        # 3. Ищем частичное вхождение (начиная с самых длинных ключей)
        sorted_keys = sorted(WALL_MATERIAL_MAP.keys(), key=len, reverse=True)
        for ru_key in sorted_keys:
            if ru_key in clean_val:
                return cast(Optional[str], WALL_MATERIAL_MAP[ru_key])

        # 4. ВАЖНО: Если значение было, но мы его не распознали - возвращаем 'other'
        return "other"

    @classmethod
    def normalize_electricity(cls, raw_value: str | None) -> bool | None:
        if not raw_value:
            return None
        clean_val = raw_value.strip().lower()

        if not clean_val or clean_val in ["нет", "отсутствует", "false"]:
            return False

        return True  # "рядом" - это по сути "нет", но лучше вернуть NULL (неизвестно)

    @classmethod
    def normalize_water_source(cls, raw_value: str | None) -> str | None:
        """
        Нормализует источник воды для загородных домов.
        Возвращает 'other', если вода есть (например, "горячая"), но тип источника неясен.
        """
        # 1. Если данных нет вообще (в источнике пусто) - оставляем NULL
        if not raw_value:
            return None

        clean_val = raw_value.strip().lower()
        if not clean_val or clean_val == "nan":
            return None

        # 2. Ищем точное совпадение в ключах словаря
        if clean_val in WATER_MAP:
            return cast(Optional[str], WATER_MAP[clean_val])

        # 3. Ищем частичное вхождение (начиная с самых длинных ключей)
        sorted_keys = sorted(WATER_MAP.keys(), key=len, reverse=True)
        for ru_key in sorted_keys:
            if ru_key in clean_val:
                return cast(Optional[str], WATER_MAP[ru_key])

        # 4. ВАЖНО: Если пришло "горячая" или "холодная" (вода есть, но источник не указан)
        # или любое другое неизвестное слово - возвращаем 'other'
        return "other"

    @classmethod
    def determine_hot_water(cls, realt_water: str | None, kufar_hot_water: bool | None) -> bool | None:
        """
        Определяет наличие горячей воды, собирая данные с обоих парсеров.
        """
        # 1. Если есть четкий флаг с Kufar (re_hot_water)
        if kufar_hot_water is not None:
            return kufar_hot_water

        # 2. Ищем упоминание в текстовом поле Realt
        if realt_water:
            clean_val = str(realt_water).strip().lower()
            if "горячая" in clean_val:
                return True
            if "холодная" in clean_val:
                return False  # Указано только холодная, значит горячей нет

        return None

    @classmethod
    def normalize_house_type(cls, raw_value: str | None) -> str | None:
        """
        Нормализует вид загородного объекта.
        Если тип не распознан, возвращает 'other'.
        """
        # 1. Если поле вообще пустое в источнике - возвращаем NULL (None)
        if not raw_value:
            return None

        clean_val = raw_value.strip().lower()
        if not clean_val or clean_val == "nan":
            return None

        # 2. Ищем точное совпадение в ключах словаря
        if clean_val in HOUSE_TYPE_MAP:
            return cast(Optional[str], HOUSE_TYPE_MAP[clean_val])

        # 3. Ищем частичное вхождение (начиная с самых длинных ключей)
        sorted_keys = sorted(HOUSE_TYPE_MAP.keys(), key=len, reverse=True)
        for ru_key in sorted_keys:
            if ru_key in clean_val:
                return cast(Optional[str], HOUSE_TYPE_MAP[ru_key])

        # 4. Если значение было, но мы его не распознали - возвращаем 'other'
        return "other"

    @classmethod
    def normalize_roof(cls, raw_value: str | None) -> str | None:
        """
        Нормализует материал крыши дома.
        Если материал не распознан, возвращает 'other'.
        """
        # 1. Если данных нет вообще - оставляем NULL
        if not raw_value:
            return None

        clean_val = raw_value.strip().lower()
        if not clean_val:
            return None

        # 2. Ищем точное совпадение в ключах словаря
        if clean_val in ROOF_MAP:
            return cast(Optional[str], ROOF_MAP[clean_val])

        # 3. Ищем частичное вхождение (начиная с самых длинных ключей)
        sorted_keys = sorted(ROOF_MAP.keys(), key=len, reverse=True)
        for ru_key in sorted_keys:
            if ru_key in clean_val:
                return cast(Optional[str], ROOF_MAP[ru_key])

        # 4. ВАЖНО: Если значение было, но мы его не распознали - возвращаем 'other'
        return "other"

    @classmethod
    def normalize_heating(cls, raw_value: str | None) -> str | None:
        """
        Нормализует тип отопления в доме.
        Если значение не распознано, возвращает 'other'.
        """
        # 1. Если данных нет вообще - оставляем NULL
        if not raw_value:
            return None

        clean_val = raw_value.strip().lower()
        if not clean_val:
            return None

        # 2. Ищем точное совпадение в ключах словаря
        if clean_val in HEATING_MAP:
            return cast(Optional[str], HEATING_MAP[clean_val])

        # 3. Ищем частичное вхождение (начиная с самых длинных ключей)
        sorted_keys = sorted(HEATING_MAP.keys(), key=len, reverse=True)
        for ru_key in sorted_keys:
            if ru_key in clean_val:
                return cast(Optional[str], HEATING_MAP[ru_key])

        # 4. Если значение было, но мы его не распознали - возвращаем 'other'
        return "other"

    @classmethod
    def normalize_sewage(cls, raw_value: str | None) -> str | None:
        """
        Нормализует тип канализации в доме.
        Если значение не распознано, возвращает 'other'.
        """
        # 1. Если данных нет вообще - оставляем NULL
        if not raw_value:
            return None

        clean_val = raw_value.strip().lower()
        if not clean_val:
            return None

        # 2. Ищем точное совпадение в ключах словаря
        if clean_val in SEWAGE_MAP:
            return cast(Optional[str], SEWAGE_MAP[clean_val])

        # 3. Ищем частичное вхождение (начиная с самых длинных ключей)
        sorted_keys = sorted(SEWAGE_MAP.keys(), key=len, reverse=True)
        for ru_key in sorted_keys:
            if ru_key in clean_val:
                return cast(Optional[str], SEWAGE_MAP[ru_key])

        # 4. ВАЖНО: Если значение было, но мы его не распознали - возвращаем 'other'
        return "other"

    @classmethod
    def normalize_gas(cls, raw_value: str | None) -> str | None:
        """
        Нормализует тип газификации дома.
        Если значение не распознано, возвращает 'other'.
        """
        # 1. Если данных нет вообще - оставляем NULL
        if not raw_value:
            return None

        clean_val = raw_value.strip().lower()
        if not clean_val or clean_val == "nan":
            return None

        # 2. Ищем точное совпадение в ключах словаря
        if clean_val in GAS_MAP:
            return cast(Optional[str], GAS_MAP[clean_val])

        # 3. Ищем частичное вхождение (начиная с самых длинных ключей)
        sorted_keys = sorted(GAS_MAP.keys(), key=len, reverse=True)
        for ru_key in sorted_keys:
            if ru_key in clean_val:
                return cast(Optional[str], GAS_MAP[ru_key])

        # 4. ВАЖНО: Если значение было, но мы его не распознали - возвращаем 'other'
        return "other"

    @classmethod
    def normalize_land_rights(cls, raw_value: str | None) -> str | None:
        """
        Нормализует правовой статус земли.
        Если статус не распознан, возвращает 'other'.
        """
        # 1. Если данных нет вообще - оставляем NULL
        if not raw_value:
            return None

        clean_val = raw_value.strip().lower()
        if not clean_val:
            return None

        # 2. Ищем точное совпадение в ключах словаря
        if clean_val in LAND_RIGHTS_MAP:
            return cast(Optional[str], LAND_RIGHTS_MAP[clean_val])

        # 3. Ищем частичное вхождение (начиная с самых длинных ключей)
        sorted_keys = sorted(LAND_RIGHTS_MAP.keys(), key=len, reverse=True)
        for ru_key in sorted_keys:
            if ru_key in clean_val:
                return cast(Optional[str], LAND_RIGHTS_MAP[ru_key])

        # 4. ВАЖНО: Если значение было, но мы его не распознали - возвращаем 'other'
        return "other"

    # @classmethod
    # def normalize_repair(cls, raw_value: Optional[str]) -> Optional[str]:
    #     if not raw_value:
    #         return None
    #     # Приводим к нижнему регистру и удаляем лишние пробелы
    #     clean_val = raw_value.strip().lower()
    #     result: Optional[str] = REPAIR_MAP.get(clean_val, None)
    #     return result  # Если не нашли - возвращаем NULL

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

    @classmethod
    def normalize_bathroom(cls, count_with_toilet: int | None, count_without_toilet: int | None) -> str | None:

        # Считаем общее количество "мокрых точек"
        total_bathrooms = (count_with_toilet or 0) + (count_without_toilet or 0)

        # Если мокрых точек 2 или больше
        if total_bathrooms >= 2:
            return "multiple"

        # Если есть 1 раздельный (например, 0 совмещенных и 1 ванная без туалета)
        if count_without_toilet == 1:
            return "separated"

        # Если есть 1 совмещенный
        if count_with_toilet == 1:
            return "combined"

        return "other"
