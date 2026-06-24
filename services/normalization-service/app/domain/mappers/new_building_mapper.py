import re
from typing import Any, Tuple


class NewBuildingMapper:
    """Маппер для нормализации данных жилых комплексов (новостроек)."""

    @classmethod
    def parse_kufar_deadline(cls, raw_deadline: Any) -> Tuple[bool, int | None, int | None]:
        """
        Парсит куфаровский срок сдачи (например, "1 квартал 2027" или "Сдан")
        Возвращает кортеж: (is_completed, quarter, year)
        """
        if not raw_deadline:
            return False, None, None

        clean_val = str(raw_deadline).strip().lower()

        if "сдан" in clean_val:
            return True, None, None

        # Ищем паттерн: цифра квартала и 4 цифры года
        match = re.search(r"(\d)\s*квартал\s*(\d{4})", clean_val)
        if match:
            return False, int(match.group(1)), int(match.group(2))

        return False, None, None

    @classmethod
    def parse_kufar_floors_range(cls, floor_options: Any) -> Tuple[int | None, int | None]:
        """
        Принимает массив этажей (например, [10.0, 16.0, 19.0])
        и возвращает (min_floor, max_floor).
        """
        # 1. Если данных нет - возвращаем пустые значения
        if not floor_options:
            return None, None

        # 2. На случай, если из RabbitMQ пришла строка-массив (например, "[10.0, 16.0]")
        # безопасно парсим её в настоящий список Python
        if isinstance(floor_options, str):
            import json

            try:
                floor_options = json.loads(floor_options)
            except (json.JSONDecodeError, TypeError):
                return None, None

        # 3. Если это не список, мы не можем с ним работать
        if not isinstance(floor_options, list):
            return None, None

        # 4. Безопасно конвертируем элементы списка в целые числа (int)
        nums = []
        for x in floor_options:
            try:
                nums.append(int(float(x)))
            except (ValueError, TypeError):
                continue  # Игнорируем битые элементы, если они попадутся

        # 5. Если после очистки список пуст
        if not nums:
            return None, None

        # 6. Возвращаем минимум и максимум
        return min(nums), max(nums)
