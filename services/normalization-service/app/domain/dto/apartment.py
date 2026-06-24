from typing import Any, Optional

from pydantic import BaseModel

from app.domain.exceptions import DomainError
from app.domain.mappers.apartment_mapper import ApartmentMapper
from app.domain.mappers.general_mapper import GeneralMapper


class PropertyApartmentDTO(BaseModel):
    """
    DTO, отражающий структуру таблицы property_apartments в PostgreSQL.
    """

    property_id: str  # Будет заполняться ID из general_properties

    # Числовые параметры
    rooms: int | None
    floor: int | None
    building_floors: int | None
    year_built: int | None

    # Площади
    area_total: float | None
    area_living: float | None
    area_kitchen: float | None
    ceiling_height: float | None

    is_new_build: bool = False
    price_per_square_meter: float | None
    price_total_for_min_days: float | None

    # Справочники (Вместо INT мы храним строковые ключи,
    # репозиторий сам поменяет их на INT при записи в БД)
    repair_type_key: Optional[str] = None
    bathroom_type_key: Optional[str] = None
    balcony_type_key: Optional[str] = None
    wall_material_key: Optional[str] = None

    @classmethod
    def from_raw_payload(cls, property_id: str, payload: dict[str, Any]) -> "PropertyApartmentDTO":
        """
        Фабричный метод. Берет сырой JSON (payload) и прогоняет его через мапперы.
        """

        # На Куфаре это flat_new_building, на Реалте is_new_build
        # is_new_build = bool(payload.get("flat_new_building") or payload.get("is_new_build") or False)

        is_new_build = False
        # 1. Если есть явный флаг (с Realt или Kufar) - верим ему
        explicit_new = payload.get("flat_new_building") or payload.get("is_new_build")
        if explicit_new is not None:
            is_new_build = bool(explicit_new)
        # 2. Если явного флага нет, но Kufar прислал condition == 'Новое'
        elif str(payload.get("condition", "")).strip().lower() == "новое":
            year = payload.get("year_built")
            if year and int(year) >= 2022:
                is_new_build = True

        price_per_square_meter = GeneralMapper.extract_m2_price(payload, "usd")
        payload["price_per_square_meter"] = price_per_square_meter
        price_total_for_min_days = payload.get("price_total_for_min_days")

        # --- Вызов мапперов для справочников ---
        repair_key = ApartmentMapper.normalize_repair(payload.get("repair_state") or payload.get("repair"))
        balcony_key = ApartmentMapper.normalize_balcony(payload.get("balcony_type"))
        bathroom_key = ApartmentMapper.normalize_bathroom(
            raw_bathroom_type=payload.get("bathroom_type"),
            count_with_toilet=payload.get("count_bathroom_with_toilet"),
            count_without_toilet=payload.get("count_bathroom_without_toilet"),
        )
        wall_material_key = ApartmentMapper.normalize_wall_material(
            payload.get("house_wall_material") or payload.get("wall_material")
        )

        # Конвертация высоты потолков (часто приходит как строка "от 2.5 м")
        raw_ceiling = payload.get("flat_ceiling_height") or payload.get("ceiling_height")
        ceiling_height = None
        if raw_ceiling:
            try:
                # Извлекаем первую цифру из строки (например, из "от 2.7 м")
                ceiling_height = float("".join(c for c in str(raw_ceiling) if c.isdigit() or c == "."))
            except ValueError as err:
                raise DomainError("Invalid coordinates") from err

        return cls(
            property_id=property_id,
            rooms=payload.get("rooms"),
            floor=payload.get("floor"),
            building_floors=payload.get("building_floors") or payload.get("house_building_floors"),
            year_built=payload.get("year_built"),
            area_total=payload.get("area_total"),
            area_living=payload.get("area_living"),
            area_kitchen=payload.get("area_kitchen"),
            price_per_square_meter=price_per_square_meter,
            price_total_for_min_days=price_total_for_min_days,
            ceiling_height=ceiling_height,
            is_new_build=is_new_build,
            repair_type_key=repair_key,
            bathroom_type_key=bathroom_key,
            balcony_type_key=balcony_key,
            wall_material_key=wall_material_key,
        )
