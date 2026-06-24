from typing import Optional

from app.domain.mappers.dicts import REPAIR_MAP, WALL_MATERIAL_MAP


class ApartmentMapper:
    """
    Класс, отвечающий за приведение сырых значений парсеров к строгим ID нашей БД.
    В реальном проекте вместо строк ('euro') функция должна возвращать ID из БД (например, 1).
    Для наглядности здесь возвращаются строковые ключи.
    """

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
    def normalize_balcony(cls, raw_value: str | None) -> str | None:
        if not raw_value:
            return None

        clean_val = raw_value.strip().lower()

        # 1. Сначала отсекаем отсутствие
        if "нет" in clean_val:
            return "none"

        # 2. Ищем множественные балконы (самый сложный кейс)
        if any(word in clean_val for word in ["два", "2", "3", "балкон и лоджия", "балкон+терраса"]):
            return "multiple"

        # 3. Ищем террасы
        if any(word in clean_val for word in ["терраса", "веранда"]):
            return "terrace"

        # 4. Ищем лоджии
        if "лоджия" in clean_val:
            return "loggia"

        # 5. Ищем балконы (или общее слово "Есть" с Куфара)
        if any(word in clean_val for word in ["балкон", "есть", "бз"]):
            return "balcony"

        return "other"

    @classmethod
    def normalize_bathroom(
        cls, raw_bathroom_type: str | None, count_with_toilet: int | None, count_without_toilet: int | None
    ) -> str | None:
        """
        Умный маппер, который анализирует и текст, и числа.
        """
        # --- СЦЕНАРИЙ 1: Есть текстовое поле (Kufar и большая часть Realt) ---
        if raw_bathroom_type:
            clean_val = raw_bathroom_type.strip().lower()

            # Проверяем на множественность
            if any(word in clean_val for word in ["два", "три", "2", "3", "4"]):
                return "multiple"

            if "раздельн" in clean_val:
                return "separated"

            if "совмещен" in clean_val:
                return "combined"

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
            return WALL_MATERIAL_MAP[clean_val]

        # 3. Ищем частичное вхождение (начиная с самых длинных ключей)
        sorted_keys = sorted(WALL_MATERIAL_MAP.keys(), key=len, reverse=True)
        for ru_key in sorted_keys:
            if ru_key in clean_val:
                return WALL_MATERIAL_MAP[ru_key]

        # 4. ВАЖНО: Если значение было, но мы его не распознали - возвращаем 'other'
        return "other"
