from typing import Sequence

from app.domain.dto.enriched_record import EnrichedRecord
from app.pkg.rabbitmq.publisher import MessagePayload, Publisher
from app.service.outgoing_ports.publisher import PublisherPort


class RabbitMQBatchPublisherAdapter(PublisherPort):
    def __init__(self, publisher: Publisher, routing_key: str):
        self.publisher = publisher
        self.routing_key = routing_key

    async def publish_batch(self, records_with_ids: Sequence[tuple[int, EnrichedRecord]]) -> list[int]:
        if not records_with_ids:
            return []

        # logger = ctx.get_logger()
        payloads: list[MessagePayload] = []

        # 1. Формируем список задач (тасок) для отправки
        for msg_id, record in records_with_ids:
            # Pydantic DTO в JSON байты
            json_bytes = record.model_dump_json(exclude_none=True).encode("utf-8")

            headers = {
                "x-trace-id": record.trace_id,
            }

            payloads.append(
                MessagePayload(
                    routing_key=self.routing_key,
                    body=json_bytes,
                    headers=headers,
                    correlation_id=msg_id,  # Сохраняем Delivery Tag!
                )
            )

        # 2. Вызываем наш новый крутой метод из пакета
        # Он вернет список message_id (Delivery Tag), которые упали.
        failed_ids = await self.publisher.publish_batch(payloads)

        # Mypy может ругаться, что failed_ids имеет тип list[Any],
        # так как мы не типизировали correlation_id жестко. Приводим тип:
        return [int(fid) for fid in failed_ids]
