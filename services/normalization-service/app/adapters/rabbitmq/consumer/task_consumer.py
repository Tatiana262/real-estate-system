import asyncio
import uuid

from aio_pika.abc import AbstractIncomingMessage
from pydantic import ValidationError

from app.adapters.incoming_ports.normalization_processor import BatchItem, NormalizationProcessor
from app.domain.exceptions import DomainError
from app.pkg.context import ctx
from app.pkg.rabbitmq.batch_consumer import BatchConsumer, ConsumerConfig
from app.pkg.rabbitmq.connection import ConnectionManager
from app.pkg.rabbitmq.errors import FatalRabbitError, RequeueRabbitError

from .dto import NormalizationTaskDTO

POTENTIAL_SHORT_TERM_ERROR_SLEEP = 30.0


class RabbitMQTaskConsumerAdapter:
    """
    Basic adapter for consumers. Contains all common transport logic.
    """

    def __init__(
        self,
        consumer_cfg: ConsumerConfig,
        batch_size: int,
        batch_timeout_sec: float,
        conn_manager: ConnectionManager,
        processor: NormalizationProcessor,
    ) -> None:

        # Создаем пакетный консьюмер, передавая ему НАШ метод-обработчик
        self.consumer = BatchConsumer(
            config=consumer_cfg,
            handler=self._batch_message_handler,
            batch_size=batch_size,
            batch_timeout_sec=batch_timeout_sec,
            conn_manager=conn_manager,
        )
        self.processor = processor

    async def _batch_message_handler(self, deliveries: list[AbstractIncomingMessage]) -> dict[int, Exception]:
        """General logic for batch processing, independent of strategy."""
        ctx.clear_context()
        batch_trace_id = str(uuid.uuid4())
        ctx.bind_context(
            batch_trace_id=batch_trace_id,
            batch_size=len(deliveries),
        )

        logger = ctx.get_logger()
        logger.info("Processing new batch")

        failed_map: dict[int, Exception] = {}
        batch_items: list[BatchItem] = []

        logger.debug("Processing new batch")
        # 1. Парсинг DTO
        for d in deliveries:
            if d.delivery_tag is None:
                continue

            trace_id = ""
            if isinstance(d.headers, dict):
                # Достаем заголовок. В Python словари возвращают None, если ключа нет
                trace_id_raw = d.headers.get("x-trace-id")
                if isinstance(trace_id_raw, str):
                    trace_id = trace_id_raw

            if not trace_id:
                trace_id = str(uuid.uuid4())  # Фолбэк, если парсер забыл прислать

            try:
                dto = NormalizationTaskDTO.model_validate_json(d.body)

                if dto.status == "archived" and not dto.payload:
                    logger.info(
                        "Silent drop: ignoring tombstone record (no payload)",
                        item_trace_id=trace_id,
                        source=dto.source,
                        ad_id=dto.source_ad_id,
                    )
                    continue  # Переходим к следующему сообщению, всё хорошо

                batch_items.append(
                    BatchItem(
                        message_id=d.delivery_tag,
                        trace_id=trace_id,
                        source=dto.source,
                        ad_id=dto.source_ad_id,
                        category=dto.category,
                        parsed_at=dto.parsed_at,
                        status=dto.status,
                        payload=dto.payload,
                        task_id=dto.task_id,
                    )
                )
            except ValidationError as e:
                logger.error(f"invalid JSON schema: {e}", item_trace_id=trace_id, delivery_tag=d.delivery_tag)
                failed_map[d.delivery_tag] = FatalRabbitError(f"invalid JSON schema: {e}")

        if not batch_items:
            return failed_map

        # 2. Вызов абстрактного метода (полиморфизм в действии!)
        # Python сам вызовет нужный метод у конкретного наследника
        result = await self.processor.execute(batch_items)

        # 3. Обработка глобальных ошибок
        if result.batch_error:
            logger.error("Batch processing failed globally", exc_info=result.batch_error)
            processed_err: Exception

            if isinstance(result.batch_error, asyncio.CancelledError):
                processed_err = RequeueRabbitError(str(result.batch_error))
            else:
                processed_err = FatalRabbitError(f"Global error: {result.batch_error}")

            for item in batch_items:
                if result.item_errors is None or item.message_id not in result.item_errors:
                    failed_map[item.message_id] = processed_err

            return failed_map

        # 4. Обработка индивидуальных ошибок
        item_errors = result.item_errors or {}
        for msg_id, err in item_errors.items():
            if isinstance(err, (DomainError)):
                failed_map[msg_id] = FatalRabbitError(f"Domain error: {err}")
            else:
                logger.warning(
                    "Message marked as erroneous (will be sent as NACK)", delivery_tag=msg_id, error_msg=str(err)
                )
                failed_map[msg_id] = err

        logger.debug(f"Batch processed. Failed count: {len(failed_map)}")
        return failed_map

    async def start(self) -> None:
        await self.consumer.start_consuming()

    async def close(self) -> None:
        await self.consumer.close()

    async def setup(self) -> None:
        await self.consumer.setup()
