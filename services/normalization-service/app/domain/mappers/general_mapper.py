from enum import Enum
from typing import Any


class PriceType(str, Enum):
    TOTAL = "total"  # За весь объект
    PER_M2 = "per_m2"  # За квадратный метр
    PER_PERSON = "per_person"  # За человека


class GeneralMapper:
    """
    Маппер для приведения базовых свойств объявления к эталонным типам БД.
    """

    @classmethod
    def extract_price(
        cls, payload: dict[str, Any], currency: str, category: str, source: str
    ) -> tuple[float | None, PriceType]:
        currency = currency.lower()

        if source == "kufar" and category == "new_building":
            price_m2_kufar = payload.get(f"price_{currency}")
            if price_m2_kufar is not None:
                return float(price_m2_kufar), PriceType.PER_M2

        price = payload.get(f"price_{currency}")
        if price is not None:
            return float(price), PriceType.TOTAL

        price_total_for_min_days = payload.get("price_total_for_min_days")
        if price_total_for_min_days is not None:
            return float(price_total_for_min_days), PriceType.TOTAL

        price_min = payload.get(f"price_min_{currency}")
        if price_min is not None:
            return float(price_min), PriceType.TOTAL

        price_max = payload.get(f"price_max_{currency}")
        if price_max is not None:
            return float(price_max), PriceType.TOTAL

        price_ex = payload.get(f"price_ex_{currency}")
        if price_ex is not None:
            return float(price_ex), PriceType.TOTAL

        price_per_person = payload.get(f"price_per_person_{currency}")
        if price_per_person is not None:
            return float(price_per_person), PriceType.PER_PERSON

        price_m2 = cls.extract_m2_price(payload, currency)
        if price_m2 is not None:
            return float(price_m2), PriceType.PER_M2

        rooms_info = payload.get("rooms_info")
        if isinstance(rooms_info, list) and len(rooms_info) > 0:
            prices_from_rooms = []
            for room in rooms_info:
                if not isinstance(room, dict):
                    continue
                rates = room.get("rates", [])
                if isinstance(rates, list) and len(rates) > 0:
                    first_rate = rates[0]
                    if isinstance(first_rate, dict):
                        room_price = first_rate.get("price")

                        if room_price is not None and currency == "byn":
                            try:
                                prices_from_rooms.append(float(room_price))
                            except (ValueError, TypeError):
                                pass

            if prices_from_rooms:
                return min(prices_from_rooms), PriceType.TOTAL

        return None, PriceType.TOTAL

    @classmethod
    def extract_m2_price(cls, payload: dict[str, Any], currency: str | None) -> float | None:

        if currency:
            currency = currency.lower()

        price_per_m2 = payload.get("price_per_M2")
        if price_per_m2 is not None:
            return float(price_per_m2)

        price_per_m2_cur = payload.get(f"price_per_M2_{currency}")
        if price_per_m2_cur is not None:
            return float(price_per_m2_cur)

        price_per_m2_max = payload.get(f"price_per_M2_max_{currency}")
        if price_per_m2_max is not None:
            return float(price_per_m2_max)

        price_per_m2_ex = payload.get(f"price_per_M2_ex_{currency}")
        if price_per_m2_ex is not None:
            return float(price_per_m2_ex)

        return None

    @classmethod
    def extract_currency(cls, payload: dict[str, Any]) -> str | None:
        currency = payload.get("currency")
        if currency is not None:
            return str(currency)

        rooms_info = payload.get("rooms_info")
        if isinstance(rooms_info, list) and len(rooms_info) > 0:
            for room in rooms_info:
                if not isinstance(room, dict):
                    continue
                rates = room.get("rates", [])
                if isinstance(rates, list) and len(rates) > 0:
                    first_rate = rates[0]
                    if isinstance(first_rate, dict):
                        room_currency = first_rate.get("currency")

                        if room_currency is not None:
                            return str(room_currency)

        return None

    # @classmethod
    # def determine_seller_type(cls, payload: dict[str, Any], cat: str) -> str:
    #     """
    #     Определяет тип продавца: 'owner', 'agency', 'developer', 'unknown'.
    #     Логика построена на приоритетном анализе флагов и текстовых полей.
    #     """
    #     # 1. Сначала проверяем явное текстовое поле (Realt)
    #     seller_text = str(payload.get("seller", "")).strip().lower()
    #     if seller_text == "агентство":
    #         return "agency"
    #     if seller_text == "хозяин":
    #         return "owner"

    #     # 2. Проверяем явный boolean флаг
    #     # (На Kufar это is_agency, на Realt тоже is_agency, вычисляемое из наличия объекта Agency)
    #     is_agency_flag = payload.get("is_agency")
    #     if is_agency_flag is True:
    #         return "agency"

    #     # 3. Проверка на наличие корпоративной информации (companyInfo / agency_unp)
    #     # Если есть УНП или инфа о компании, с вероятностью 99% это юр. лицо (Агентство или Застройщик)
    #     has_company_info = bool(
    #         payload.get("companyInfo")
    #         or payload.get("company_info")
    #         or payload.get("agency_unp")
    #         or payload.get("vat_number")
    #     )

    #     # if cat == "new_building" or has_company_info:
    #     #     return "developer"

    #     # 5. Если есть данные компании, но это не новостройка - это агентство
    #     if has_company_info:
    #         return "agency"

    #     # 6. Если ничего не подошло (is_agency == False и нет companyInfo) - это собственник
    #     if is_agency_flag is False:
    #         return "owner"

    #     return "unknown"

    # @classmethod
    # def determine_seller_name(cls, payload: dict[str, Any], seller_type: str) -> str | None:
    #     """
    #     Вычисляет имя продавца. Использует каскадный поиск по всем возможным полям.
    #     Для агентств приоритет отдается названиям компаний, для собственников - именам.
    #     """
    #     # --- СЦЕНАРИЙ А: ПРОДАВЕЦ - АГЕНТСТВО (или ЗАСТРОЙЩИК) ---
    #     if seller_type in ("agency", "developer"):
    #         # Ищем название компании
    #         company_name = (
    #             payload.get("agency_title")  # Realt
    #             or (payload.get("company_info") or {}).get("officialTitle")  # Realt
    #             or (payload.get("company_info") or {}).get("title")  # Realt
    #             or (payload.get("companyInfo") or {}).get("officialTitle")  # Realt
    #             or (payload.get("companyInfo") or {}).get("title")  # Realt
    #             or payload.get("trademark")  # Kufar
    #             or payload.get("seller_name")  # Kufar (часто пишет ООО Ромашка в имя)
    #         )
    #         if company_name and str(company_name).strip():
    #             return str(company_name).strip()

    #     # --- СЦЕНАРИЙ Б: ПРОДАВЕЦ - СОБСТВЕННИК (или имя агента, если название компании не нашли) ---
    #     # 1. Пытаемся собрать полное имя из составных частей (Realt)
    #     first_name = payload.get("agent_first_name") or payload.get("name")
    #     last_name = payload.get("agent_last_name") or payload.get("surname")
    #     patronymic = payload.get("patronymic")

    #     full_name_parts = [p for p in [last_name, first_name, patronymic] if p and str(p).strip()]
    #     if full_name_parts:
    #         return " ".join(str(p).strip() for p in full_name_parts)

    #     # 2. Ищем в готовых полях с именем (Kufar/Realt)
    #     person_name = (
    #         payload.get("contact_name")  # Realt
    #         or payload.get("contact_person")  # Realt / Kufar
    #         or payload.get("seller_name")  # Kufar
    #     )
    #     if person_name and str(person_name).strip():
    #         return str(person_name).strip()

    #     # 3. Самый крайний случай (попытка вытащить хоть что-то)
    #     # Если вообще ничего нет, но есть email, берем первую часть до @
    #     email = payload.get("contact_email") or payload.get("agent_email")
    #     if email and "@" in str(email):
    #         return str(email).split("@")[0].strip()

    #     return None

    # @classmethod
    # def extract_contact_phones(cls, payload: dict[str, Any]) -> list[str]:
    #     """
    #     Извлекает и очищает телефоны. На Kufar/Realt это может быть строка через запятую или список.
    #     """
    #     phones_raw = payload.get("contact_phones")

    #     if not phones_raw:
    #         return []

    #     if isinstance(phones_raw, list):
    #         # Если уже список - просто очищаем каждый элемент от пробелов
    #         return [str(p).strip() for p in phones_raw if str(p).strip()]

    #     if isinstance(phones_raw, str):
    #         # Если строка - пытаемся разбить по запятой (иногда парсеры так склеивают)
    #         return [p.strip() for p in phones_raw.split(",") if p.strip()]

    #     return []
