from abc import ABC, abstractmethod
from typing import Sequence

from app.domain.dto.enriched_record import EnrichedRecord


class PublisherPort(ABC):
    @abstractmethod
    async def publish_batch(self, records_with_ids: Sequence[tuple[int, EnrichedRecord]]) -> list[int]:
        """
        Публикует батч.
        Возвращает список message_id (DeliveryTag), которые НЕ удалось опубликовать.
        """
        pass
