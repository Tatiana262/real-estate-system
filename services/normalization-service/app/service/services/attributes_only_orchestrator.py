from app.adapters.incoming_ports.normalization_processor import BatchItem, BatchResult
from app.domain.dto.enriched_record import EnrichedRecord
from app.domain.entities import AdToNormalize
from app.domain.exceptions import DomainError
from app.domain.factory import AdEntityFactory
from app.pkg.context import ctx
from app.service.outgoing_ports.publisher import PublisherPort
from app.service.services.normalization_service import DataNormalizationService


class AttributesOnlyOrchestratorUseCase:
    def __init__(self, norm_service: DataNormalizationService, publisher: PublisherPort):
        self.norm_service = norm_service
        self.publisher = publisher

    async def execute(self, items: list[BatchItem]) -> BatchResult:
        logger = ctx.get_logger()
        logger.info("Batch Processing Started (ATTRIBUTES ONLY)", count=len(items))

        result = BatchResult(item_errors={})

        valid_items: list[tuple[BatchItem, AdToNormalize]] = []
        for item in items:
            logger.debug("New item processing", item_trace_id=item.trace_id)
            try:
                ad = AdEntityFactory.create_from_raw(
                    source_str=item.source,
                    ad_id=item.ad_id,
                    category=item.category,
                    status=item.status,
                    parsed_at=item.parsed_at,
                    raw_data=item.payload,
                )
                valid_items.append((item, ad))
            except DomainError as e:
                result.item_errors[item.message_id] = e
                logger.warning(f"Domain validation error: {e}", item_trace_id=item.trace_id)

        if not valid_items:
            return result

        records_to_publish: list[tuple[int, EnrichedRecord]] = []
        for item, ad in valid_items:
            try:
                record = self.norm_service.normalize_ad(ad, item.payload, item.trace_id, item.task_id)
                records_to_publish.append((item.message_id, record))
            except Exception as e:
                result.item_errors[item.message_id] = e

        if records_to_publish:
            logger.info("Publishing results to RabbitMQ")

            # Отправляем батч параллельно. Метод вернет список ID, которые не пролезли.
            failed_ids = await self.publisher.publish_batch(records_to_publish)

            if failed_ids:
                logger.warning(f"Failed to publish {len(failed_ids)} messages")
                for msg_id in failed_ids:
                    # Помечаем эти сообщения как ошибочные.
                    # Консьюмер сделает им Nack, и они улетят в Retry-очередь!
                    result.item_errors[msg_id] = Exception("Publisher confirm failed")
            else:
                logger.info("Successfully published", count=len(records_to_publish))

        return result
