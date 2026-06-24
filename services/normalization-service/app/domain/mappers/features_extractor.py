from typing import Any


class FeaturesExtractor:
    FEATURES_MAP = {
        # === 1. ПЛОЩАДИ И ГЕОМЕТРИЯ ===
        "area_total": "area_total",
        "area_living": "area_living",
        "area_kitchen": "area_kitchen",
        "area_snb": "area_snb",
        "area_balcony": "area_balcony",
        "area_max": "area_max",
        "area_min": "area_min",
        "area_plot": "area_plot",
        "re_outbuildings_size": "outbuildings_size",
        "building_width": "building_width",
        "building_length": "building_length",
        "portion": "portion",
        "portion_text": "portion_text",
        "ground_area_min": "ground_area_min",
        "ground_area_max": "ground_area_max",
        # === 2. ЭТАЖНОСТЬ И ПЛАНИРОВКА ===
        "floor": "floor",
        "building_floors": "building_floors",
        "house_building_floors": "building_floors",
        "floors_min": "floors_min",
        "floors_max": "floors_max",
        "floor_type": "floor_type",
        "ground_type": "ground_type",
        "layout": "layout",
        "layout_options": "layout_options",
        "floor_options": "floor_options",
        # === 3. КОМНАТЫ И СПАЛЬНЫЕ МЕСТА ===
        "rooms": "rooms",
        "separate_rooms": "separate_rooms",
        "rooms_total": "rooms_total",
        "rooms_rented": "rooms_rented",
        "rooms_info": "rooms_info",
        "room_options": "room_options",
        "commercial_rooms": "commercial_rooms",
        "commercial_rooms_min": "commercial_rooms_min",
        "commercial_rooms_max": "commercial_rooms_max",
        "isolate_rooms": "isolate_rooms",
        "neighbors": "neighbors",
        # Спальные места
        "beds": "beds",
        "number_of_beds": "beds",
        "flat_rent_couchettes": "beds",
        "house_rent_couchettes": "beds",
        "re_double_beds": "beds_double",
        "re_single_beds": "beds_single",
        "sleeping_places": "sleeping_places",
        # === 4. ХАРАКТЕРИСТИКИ ЗДАНИЯ И ИНТЕРЬЕР ===
        "year_built": "year_built",
        "overhaul_year": "repair_year",
        "repair_year": "repair_year",
        "ceiling_height": "ceiling_height",
        "wall_material": "wall_material",
        "house_wall_material": "wall_material",
        "roof_material": "roof_material",
        "house_roof_material_type": "roof_material_type",
        "completion_percent": "completion_percent",
        "with_finishing": "with_finishing",
        "deadline": "deadline",
        "builder": "builder",
        "new_build_complex_title": "new_build_complex_title",
        "repair": "repair",
        "repair_state": "repair",
        "flat_repair": "repair",
        "commercial_repair": "repair",
        "condition": "condition",
        "building_state": "building_state",
        "has_furniture": "has_furniture",
        "bathroom_type": "bathroom_type",
        "balcony_type": "balcony_type",
        "is_balcony": "is_balcony",
        "elevator": "elevator",
        "kitchen": "kitchen_type",
        # === 5. КОММУНИКАЦИИ ===
        "electricity": "electricity",
        "re_electricity": "electricity",
        "electricity_power": "electricity_power",
        "water": "water",
        "re_water": "water",
        "heating": "heating",
        "re_heating": "heating",
        "sewage": "sewage",
        "re_sewage": "sewage",
        "gas": "gas",
        "re_gaz": "gas",
        "house_gas": "gas",
        "re_hot_water": "hot_water",
        "phone": "has_phone",
        "phones": "phones_count",
        # === 6. ПАРКОВКА И ГАРАЖ ===
        "has_parking_place": "has_parking_place",
        "has_garage": "has_garage",
        "parking_places": "parking_places",
        "parking_type": "parking_type",
        "parking": "parking_details",
        # === 7. УДОБСТВА И СПИСКИ (ОБЪЕДИНЕНИЕ) ===
        "flat_building_improvements": "improvements",
        "house_improvements": "improvements",
        "flat_improvement": "improvements",
        "garage_improvements": "improvements",
        "commercial_improvements": "improvements",
        "improvements": "improvements",
        "infrastructure": "infrastructure",
        "extra_info": "extra_info",
        "flat_kitchen": "kitchen_equipment",
        "kitchen_equipment": "kitchen_equipment",
        "flat_bath": "bathroom_equipment",
        "bathroom_facilities": "bathroom_equipment",
        "bath_items": "bathroom_equipment",
        "appliances": "appliances",
        "equipment": "equipment",
        "basic_facilities": "basic_facilities",
        "accessibility": "accessibility",
        "for_children": "child_facilities",
        "indoor_entertainment": "indoor_entertainment",
        "nearby_infrastructure_and_leisure": "nearby_infrastructure",
        "yard_equipment": "yard_equipment",
        "house_sell_area": "infrastructure",
        "house_rent_area": "infrastructure",
        "house_rent_near_area": "infrastructure",
        "house_rent_services": "services",
        "outbuildings_type": "outbuildings_type",
        # === 8. ПОСУТОЧНАЯ АРЕНДА И ПРАВИЛА ===
        "check_in_time": "check_in_time",
        "check_out_time": "check_out_time",
        "early_check_in": "early_check_in",
        "late_check_out": "late_check_out",
        "pledge": "deposit",
        "security_deposit": "deposit",
        "prepayment": "prepayment",
        "prepaid_amount": "prepaid_amount",
        "prepaid_percents": "prepaid_percents",
        "free_cancellation_date": "free_cancellation_date",
        "booking_accommodation_type": "booking_accommodation_type",
        "booking_building_type": "booking_building_type",
        "booking_type_house": "booking_type_house",
        "booking_object_description": "booking_object_description",
        "booking_object_subtype_description": "booking_object_subtype_description",
        "booking_enabled": "booking_enabled",
        "booking_parking": "booking_parking",
        "flat_rent_terms": "flat_rent_terms",
        "min_days_for_rent": "min_days_for_rent",
        "available_check_in_date": "available_check_in_date",
        "available_check_out_date": "available_check_out_date",
        "price_total_for_min_days": "price_total_for_min_days",
        "is_fully_booked": "is_fully_booked",
        "is_online_payment": "is_online_payment",
        "re_payment_online": "is_online_payment",
        "re_contactless_check_in": "contactless_check_in",
        "re_instant_approval": "instant_approval",
        "re_superhost": "superhost",
        # Правила проживания
        "pets_allowed": "pets_allowed",
        "parties_allowed": "parties_allowed",
        "smoking_allowed": "smoking_allowed",
        "children_allowed": "children_allowed",
        "re_children_possible": "children_allowed",
        "re_children_age": "children_age_restrictions",
        "infants_allowed": "infants_allowed",
        "children2to12_allowed": "children_2_to_12_allowed",
        "teens13to17_allowed": "teens_13_to_17_allowed",
        "reporting_documents_provided": "reporting_documents_provided",
        "re_business_trip": "reporting_documents_provided",
        # === 9. СДЕЛКА, ЮРИДИЧЕСКИЕ И ДРУГИЕ ХАРАКТЕРИСТИКИ ===
        "property_type": "property_type",
        "rent_type": "rent_type",
        "lease_period": "lease_period",
        "term_of_lease": "lease_period",
        "terms_of_sale": "terms_of_sale",
        "own": "ownership",
        "re_property_rights": "ownership",
        "is_new_build": "is_new_build",
        "flat_new_building": "is_new_build",
        "is_auction": "is_auction",
        "re_auction_sale": "is_auction",
        "is_price_haggle": "is_price_haggle",
        "installment_pro": "installment_possible",
        "possible_exchange": "exchange_possible",
        "privatization": "privatization",
        "provides_legal_address": "provides_legal_address",
        "nds": "vat_included",
        "has_outbuildings": "has_outbuildings",
        "re_garden_community": "in_garden_community",
        "housing_rent": "utility_bills",
        "private_type": "seller_status",
        "remuneration_type": "remuneration_type",
        "re_contract": "contract",
        "tour_3d_preview": "tour_3d_preview",
        "view": "window_view",
        "video": "video",
        "count_bathroom_with_toilet": "bathroom_with_toilet_count",
        "count_bathroom_without_toilet": "bathroom_without_toilet_count",
        "count_separate_toilet": "separate_toilet_count",
        "place": "building_location",
        "place_types": "building_location_types",
        "class": "building_class",
    }

    # 1. ОПРЕДЕЛЯЕМ ГРУППЫ ХАРАКТЕРИСТИК (И ПОРЯДОК ИХ ВЫВОДА)
    # Порядок ключей в этом словаре = порядок секций на сайте!
    FEATURE_GROUPS = {
        "Площади и этажность": [
            "area_total",
            "area_living",
            "area_kitchen",
            "area_snb",
            "area_balcony",
            "area_plot",
            "area_max",
            "area_min",
            "ground_area_min",
            "ground_area_max",
            "floor",
            "building_floors",
            "floors_min",
            "floors_max",
            "floor_type",
        ],
        "Здание и ремонт": [
            "year_built",
            "repair_year",
            "repair",
            "condition",
            "building_state",
            "wall_material",
            "roof_material",
            "roof_material_type",
            "ceiling_height",
            "is_new_build",
            "builder",
            "new_build_complex_title",
            "completion_percent",
            "with_finishing",
            "deadline",
            "building_width",
            "building_length",
            "building_class",
            "building_location",
            "building_location_types",
        ],
        "Комнаты": [
            "rooms",
            "rooms_total",
            "separate_rooms",
            "rooms_rented",
            "commercial_rooms",
            "commercial_rooms_min",
            "commercial_rooms_max",
            "isolate_rooms",
            "studio",
            "flat_open_room",
            "room_options",
            "neighbors",
        ],
        "Удобства": [
            "bathroom_type",
            "bathroom_with_toilet_count",
            "bathroom_without_toilet_count",
            "separate_toilet_count",
            "balcony_type",
            "is_balcony",
            "has_furniture",
            "elevator",
            "kitchen_type",
            "window_view",
            "improvements",
            "kitchen_equipment",
            "bathroom_equipment",
            "appliances",
            "equipment",
            "basic_facilities",
            "indoor_entertainment",
        ],
        "Парковка": ["has_parking_place", "has_garage", "parking_places", "parking_type", "parking_details"],
        "Коммуникации": [
            "heating",
            "water",
            "electricity",
            "electricity_power",
            "sewage",
            "gas",
            "hot_water",
            "has_phone",
            "phones_count",
        ],
        "Территория": [
            "has_outbuildings",
            "outbuildings_type",
            "outbuildings_size",
            "in_garden_community",
            "infrastructure",
            "nearby_infrastructure",
            "child_facilities",
            "yard_equipment",
        ],
        "Сделка": [
            "property_type",
            "rent_type",
            "ownership",
            "terms_of_sale",
            "lease_period",
            "is_auction",
            "is_price_haggle",
            "exchange_possible",
            "installment_possible",
            "privatization",
            "provides_legal_address",
            "vat_included",
            "utility_bills",
            "seller_status",
            "remuneration_type",
            "contract",
            "portion",
            "portion_text",
        ],
        "Правила проживания (посуточно)": [
            "max_capacity",
            "beds",
            "beds_double",
            "beds_single",
            "sleeping_places",
            "check_in_time",
            "check_out_time",
            "early_check_in",
            "late_check_out",
            "deposit",
            "prepayment",
            "prepaid_amount",
            "prepaid_percents",
            "free_cancellation_date",
            "pets_allowed",
            "parties_allowed",
            "smoking_allowed",
            "children_allowed",
            "children_age_restrictions",
            "infants_allowed",
            "children_2_to_12_allowed",
            "teens_13_to_17_allowed",
            "reporting_documents_provided",
        ],
        "Бронирование (онлайн)": [
            "booking_accommodation_type",
            "booking_building_type",
            "booking_type_house",
            "booking_object_description",
            "booking_object_subtype_description",
            "booking_enabled",
            "booking_parking",
            "flat_rent_terms",
            "min_days_for_rent",
            "available_check_in_date",
            "available_check_out_date",
            "price_total_for_min_days",
            "is_fully_booked",
            "has_kitchen",
            "is_online_payment",
            "contactless_check_in",
            "instant_approval",
            "superhost",
        ],
    }

    @classmethod
    def extract(cls, raw_payload: dict[str, Any]) -> list[dict[str, Any]]:

        features: dict[str, Any] = {}

        # 1. Сначала собираем плоский словарь унифицированных ключей
        for raw_key, raw_value in raw_payload.items():
            if raw_value is None or raw_value == "" or raw_value == [] or raw_value == {}:
                continue

            if raw_key not in cls.FEATURES_MAP:
                continue

            if raw_key not in ("new_build_complex_title", "new_buildings_apartment_complex", "builder"):
                if isinstance(raw_value, str):
                    # .capitalize() делает первую букву большой, а остальные маленькими
                    # Если нужен строго нижний регистр, используйте raw_value.lower()
                    raw_value = raw_value.capitalize()
                elif isinstance(raw_value, list):
                    # То же самое для массивов строк (например, списков удобств)
                    raw_value = [v.capitalize() if isinstance(v, str) else v for v in raw_value]

            if raw_key == "flat_furnished" and isinstance(raw_value, bool):
                features["has_furniture"] = not raw_value
                continue

            unified_key = cls.FEATURES_MAP[raw_key]

            if unified_key in features:
                if isinstance(raw_value, list) and isinstance(features[unified_key], list):
                    features[unified_key] = list(set(features[unified_key] + raw_value))
                continue

            features[unified_key] = raw_value

        # 2. ГРУППИРУЕМ КЛЮЧИ ПО СЕКЦИЯМ
        grouped_features: list[dict[str, Any]] = []

        # Проходим по нашей карте групп. Порядок FEATURE_GROUPS будет железно сохранен в массиве!
        for group_name, group_keys in cls.FEATURE_GROUPS.items():
            group_data = {}
            for key in group_keys:
                if key in features:
                    group_data[key] = features.pop(key)

            # Добавляем группу в массив, только если в ней есть данные
            if group_data:
                grouped_features.append({"group_name": group_name, "attributes": group_data})

        # 3. Всё, что не попало ни в одну группу (фолбэк), кладем в "Дополнительно"
        if features:
            grouped_features.append({"group_name": "Дополнительно", "attributes": features})

        return grouped_features
