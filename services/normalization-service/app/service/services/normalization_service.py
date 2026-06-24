from typing import Any

from app.domain.dto.apartment import PropertyApartmentDTO
from app.domain.dto.commercial import PropertyCommercialDTO
from app.domain.dto.enriched_record import EnrichedRecord

# Импортируем ваши прекрасные DTO
from app.domain.dto.garage_and_parking import PropertyGarageDTO
from app.domain.dto.general import GeneralPropertyDTO
from app.domain.dto.hotel import PropertyHotelDTO
from app.domain.dto.house import PropertyHouseDTO
from app.domain.dto.new_building import PropertyNewBuildingDTO
from app.domain.dto.plot import PropertyPlotDTO
from app.domain.dto.room import PropertyRoomDTO
from app.domain.entities import AdToNormalize
from app.pkg.context import ctx


class DataNormalizationService:
    def normalize_ad(
        self, ad: AdToNormalize, raw_payload: dict[str, Any], trace_id: str, task_id: str
    ) -> EnrichedRecord:
        """
        Маршрутизирует сырые данные в нужные DTO фабрики в зависимости от категории.
        """
        logger = ctx.get_logger()

        # В реальной системе ID имущества может приходить из векторной базы (дедупликация).
        # Пока сгенерируем UUID для примера.

        record = EnrichedRecord(
            ad_id=ad.ad_id,
            trace_id=trace_id,
            semantic_vector=ad.semantic_vector,
            task_id=task_id,
        )

        record.general_dto = GeneralPropertyDTO.from_raw_payload(raw_payload, ad)

        try:
            if ad.category == "apartment":
                # 1. Базовые характеристики квартиры
                record.category_dto = PropertyApartmentDTO.from_raw_payload(record.general_dto.id, raw_payload)

            elif ad.category == "house":
                record.category_dto = PropertyHouseDTO.from_raw_payload(record.general_dto.id, raw_payload)

            elif ad.category == "commercial":
                record.category_dto = PropertyCommercialDTO.from_raw_payload(record.general_dto.id, raw_payload)

            elif ad.category == "garage_and_parking":
                record.category_dto = PropertyGarageDTO.from_raw_payload(record.general_dto.id, raw_payload)

            elif ad.category == "plot":
                record.category_dto = PropertyPlotDTO.from_raw_payload(record.general_dto.id, raw_payload)

            elif ad.category == "room":
                record.category_dto = PropertyRoomDTO.from_raw_payload(record.general_dto.id, raw_payload)

            elif ad.category == "new_building":
                record.category_dto = PropertyNewBuildingDTO.from_raw_payload(record.general_dto.id, raw_payload)

            elif ad.category == "hotel":
                record.category_dto = PropertyHotelDTO.from_raw_payload(record.general_dto.id, raw_payload)

        except Exception as e:
            # Pydantic выбросит ValidationError, если мапперы вернут мусор
            logger.error("DTO Normalization Error", item_trace_id=ad.ad_id, exc_info=e)
            raise e  # Пробрасываем выше, чтобы записать в item_errors


        return record
