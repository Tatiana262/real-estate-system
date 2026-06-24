import asyncio
import signal
import sys
from typing import Any

# Импорты Адаптеров
from app.adapters.ml_model.e5_embedding_adapter import E5EmbeddingAdapter
from app.adapters.rabbitmq import consts
from app.adapters.rabbitmq.consumer.task_consumer import RabbitMQTaskConsumerAdapter
from app.adapters.rabbitmq.publisher.batch_publisher import RabbitMQBatchPublisherAdapter

# Импорты конфигурации
from app.config import Config
from app.pkg.context import ctx

# from app.adapters.vector_db.qdrant_adapter import QdrantAdapter
# Импорты Домена и Use-Cases
# Импорты ML (Загрузчики)
from app.pkg.ml.e5_loader import load_e5_model
from app.pkg.rabbitmq.batch_consumer import ConsumerConfig

# Импорты RabbitMQ (наши переписанные пакеты)
from app.pkg.rabbitmq.connection import ConnectionManager
from app.pkg.rabbitmq.publisher import Publisher, PublisherConfig
from app.service.services.attributes_only_orchestrator import AttributesOnlyOrchestratorUseCase
from app.service.services.ml_service import MLInferenceService
from app.service.services.normalization_service import DataNormalizationService
from app.service.services.recompute_orchestrator import RecomputeOrchestratorUseCase


class App:
    def __init__(self, cfg: Config) -> None:
        self.cfg = cfg

        # Ресурсы, которые нужно будет закрыть при shutdown
        self.conn_manager: ConnectionManager | None = None
        self.publisher: Publisher | None = None
        self.active_consumer: RabbitMQTaskConsumerAdapter | None = None

    async def setup(self) -> None:
        logger = ctx.get_logger()
        logger.info(f"Service Initialization {self.cfg.app.name}. Worker Type: {self.cfg.app.worker_type}")

        self.conn_manager = await ConnectionManager.get_manager(self.cfg.rabbitmq.dsn)
        pub_cfg = PublisherConfig(
            exchange_name=consts.MAIN_EXCHANGE,
            exchange_type="direct",
            durable_exchange=True,
            declare_exchange_if_missing=True,
        )
        self.publisher = await Publisher.create(pub_cfg, self.conn_manager)
        bath_publisher_adapter = RabbitMQBatchPublisherAdapter(self.publisher, consts.ROUTING_KEY_QUEUE_STORE_OBJECTS)
        data_norm_service = DataNormalizationService()

        worker_type = self.cfg.app.worker_type
        if worker_type == "recompute":
            # Загружаем ML только для recompute!
            logger.debug("Loading ML Model...")
            raw_e5_model = load_e5_model(self.cfg.ml.e5_model_path)
            logger.debug("ML model loaded!")
            e5_adapter = E5EmbeddingAdapter(raw_e5_model)

            ml_inf_service = MLInferenceService(embedder=e5_adapter)

            recompute_service = RecomputeOrchestratorUseCase(
                ml_service=ml_inf_service,
                norm_service=data_norm_service,
                publisher=bath_publisher_adapter,
            )

            recompute_cfg = ConsumerConfig(
                queue_name=consts.QUEUE_RECOMPUTE_TASKS,
                routing_key_for_bind=consts.ROUTING_KEY_RECOMPUTE_TASK,
                exchange_name_for_bind=consts.MAIN_EXCHANGE,
                prefetch_count=consts.PREFETCH_COUNT_QUEUE_RECOMPUTE_TASKS,
                durable_queue=True,
                declare_queue=True,
                # Настройки ретраев
                enable_retry_mechanism=True,
                retry_exchange=consts.RETRY_EXCHANGE,
                retry_queue=consts.WAIT_QUEUE,
                retry_ttl_ms=consts.RETRY_TTL,
                final_dlx_exchange=consts.FINAL_DLX_EXCHANGE_NORMALIZATION_TASKS,
                final_dlq=consts.FINAL_DLQ_NORMALIZATION_TASKS,
                max_retries=consts.MAX_RETRIES,
            )

            # Сохраняем в ЕДИНУЮ переменную (назовем ее active_consumer)
            self.active_consumer = RabbitMQTaskConsumerAdapter(
                consumer_cfg=recompute_cfg,
                batch_size=consts.BATCH_SIZE_QUEUE_RECOMPUTE_TASKS_CONSUMER,
                batch_timeout_sec=consts.BATCH_TIMEOUT_QUEUE_RECOMPUTE_TASKS_CONSUMER,
                processor=recompute_service,
                conn_manager=self.conn_manager,
            )

        elif worker_type == "attributes_only":
            attrs_only_service = AttributesOnlyOrchestratorUseCase(
                norm_service=data_norm_service,
                publisher=bath_publisher_adapter,
            )

            recompute_cfg = ConsumerConfig(
                queue_name=consts.QUEUE_ATTRIBUTES_ONLY_TASKS,
                routing_key_for_bind=consts.ROUTING_KEY_ATTRIBUTES_ONLY_TASK,
                exchange_name_for_bind=consts.MAIN_EXCHANGE,
                prefetch_count=consts.PREFETCH_COUNT_QUEUE_ATTRIBUTES_ONLY_TASKS,
                durable_queue=True,
                declare_queue=True,
                # Настройки ретраев
                enable_retry_mechanism=True,
                retry_exchange=consts.RETRY_EXCHANGE,
                retry_queue=consts.WAIT_QUEUE,
                retry_ttl_ms=consts.RETRY_TTL,
                final_dlx_exchange=consts.FINAL_DLX_EXCHANGE_NORMALIZATION_TASKS,
                final_dlq=consts.FINAL_DLQ_NORMALIZATION_TASKS,
                max_retries=consts.MAX_RETRIES,
            )

            # Сохраняем в ЕДИНУЮ переменную (назовем ее active_consumer)
            self.active_consumer = RabbitMQTaskConsumerAdapter(
                consumer_cfg=recompute_cfg,
                batch_size=consts.BATCH_SIZE_QUEUE_ATTRIBUTES_ONLY_TASKS,
                batch_timeout_sec=consts.BATCH_TIMEOUT_QUEUE_ATTRIBUTES_ONLY_TASKS,
                processor=attrs_only_service,
                conn_manager=self.conn_manager,
            )

        else:
            raise ValueError(f"Unknown worker type: {worker_type}")

        await self.active_consumer.setup()

        logger.info("All components have been successfully initialized")

    async def run(self) -> None:

        logger = ctx.get_logger()
        if not self.active_consumer:
            raise RuntimeError("The application is not initialized. Call setup()")

        loop = asyncio.get_running_loop()
        stop_event = asyncio.Event()

        if sys.platform != "win32":

            def _signal_handler() -> None:
                logger.warning("Termination signal received from the OS (SIGINT/SIGTERM)")
                stop_event.set()

            for sig in (signal.SIGINT, signal.SIGTERM):
                loop.add_signal_handler(sig, _signal_handler)

        # Настраиваем перехват сигналов ОС (Аналог signal.Notify в Go)
        def _signal_handler() -> None:
            logger.warning("Termination signal received from the OS (SIGINT/SIGTERM)")
            stop_event.set()

        # В Windows SIGTERM работает нестабильно, поэтому ловим базовые
        for sig in (signal.SIGINT, signal.SIGTERM):
            try:
                loop.add_signal_handler(sig, _signal_handler)
            except NotImplementedError:
                pass  # Пропуск для Windows (там add_signal_handler не поддерживается)

        # Создаем задачи-слушатели (Аналог go startListener(...))
        logger.info("Launching consumers")
        consumer_task = asyncio.create_task(self.active_consumer.start(), name=f"{self.cfg.app.worker_type}_consumer")
        consumer_tasks = [consumer_task]

        # Создаем задачу, которая ждет сигнала от ОС
        shutdown_task = asyncio.create_task(stop_event.wait(), name="ShutdownSignalListener")

        logger.info("The application is running. Waiting for messages or a stop signal")

        try:
            # wait с параметром FIRST_COMPLETED - это аналог select {} в Go.
            # Мы ждем, пока либо придет сигнал от ОС, либо упадет один из консьюмеров.
            done, pending = await asyncio.wait([shutdown_task, *consumer_tasks], return_when=asyncio.FIRST_COMPLETED)

            # Проверяем, почему мы вышли из wait
            for task in done:
                if task is not shutdown_task:
                    # Упал консьюмер!
                    exc = task.exception()
                    logger.error(f"A critical component ({task.get_name()}) terminated with an error: {exc}")
                    # Устанавливаем флаг остановки для всех остальных
                    stop_event.set()

        finally:
            # Блок finally - это аналог defer func() { ... }() в Go.
            # Он гарантированно выполнится при завершении программы или падении.
            await self._shutdown(consumer_tasks)

    async def _shutdown(self, consumer_tasks: list[asyncio.Task[Any]]) -> None:

        logger = ctx.get_logger()
        logger.info("Initiation of Graceful Shutdown")

        # 1. Отменяем asyncio таски консьюмеров.
        # Это прервет `await asyncio.wait_for` внутри BatchConsumer,
        # он поймает CancelledError и пойдет выполнять _process_leftovers()
        logger.debug("Stopping the receipt of new messages")
        for task in consumer_tasks:
            if not task.done():
                task.cancel()

        # 2. ЖДЕМ, пока консьюмеры закончат обработку последнего батча
        # и успешно отправят ACK/NACK в RabbitMQ по всё ещё открытому каналу!
        logger.debug("Waiting for current batches to finish processing")
        await asyncio.gather(*consumer_tasks, return_exceptions=True)
        logger.debug("Consumer background processes have completed")

        # 3. ТОЛЬКО ТЕПЕРЬ безопасно закрываем каналы и соединения
        if self.active_consumer:
            logger.debug("Closure of the Recompute Consumer Channel")
            await self.active_consumer.close()

        if self.publisher:
            logger.debug("Closing the RabbitMQ Event Producer")
            await self.publisher.close()

        if self.conn_manager:
            logger.debug("Closing the RabbitMQ Connection Manager")
            await self.conn_manager.close()

        logger.info("The application terminated correctly")
