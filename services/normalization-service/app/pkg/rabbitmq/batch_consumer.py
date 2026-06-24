import asyncio
from dataclasses import dataclass, field
from typing import Any, Awaitable, Callable

from aio_pika import ExchangeType
from aio_pika.abc import AbstractChannel, AbstractIncomingMessage

from app.pkg.context import ctx

from .connection import ConnectionManager
from .errors import FatalRabbitError, RequeueRabbitError
from .publisher import Publisher, PublisherConfig

# logger = logging.getLogger("rabbitmq.consumer")

BatchMessageHandler = Callable[[list[AbstractIncomingMessage]], Awaitable[dict[int, Exception]]]


@dataclass
class ConsumerConfig:
    queue_name: str
    declare_queue: bool = True
    durable_queue: bool = True
    exclusive_queue: bool = False
    auto_delete_queue: bool = False
    queue_args: dict[str, Any] = field(default_factory=dict)

    exchange_name_for_bind: str = ""
    declare_exchange_for_bind: bool = False
    exchange_type_for_bind: str = "direct"
    routing_key_for_bind: str = ""

    prefetch_count: int = 10

    enable_retry_mechanism: bool = False
    retry_exchange: str = ""
    retry_queue: str = ""
    retry_ttl_ms: int = 0
    max_retries: int = 3

    final_dlx_exchange: str = ""
    final_dlq: str = ""
    final_dlq_routing_key: str = ""


class BatchConsumer:
    def __init__(
        self,
        config: ConsumerConfig,
        handler: BatchMessageHandler,
        batch_size: int,
        batch_timeout_sec: float,
        conn_manager: ConnectionManager,
    ) -> None:
        self.config = config
        self.handler = handler
        self.batch_size = batch_size
        self.batch_timeout_sec = batch_timeout_sec
        self.conn_manager = conn_manager

        self.channel: AbstractChannel | None = None
        self.actual_queue_name = config.queue_name
        self.final_dlx_publisher: Publisher | None = None

        # Строгая типизация очереди
        self._internal_queue: asyncio.Queue[AbstractIncomingMessage] = asyncio.Queue()

    async def setup(self) -> None:
        self.channel = await self.conn_manager.get_channel()

        if self.config.prefetch_count < self.batch_size:
            self.config.prefetch_count = self.batch_size

        await self.channel.set_qos(prefetch_count=self.config.prefetch_count)

        args = self.config.queue_args.copy()
        if self.config.enable_retry_mechanism:
            args["x-dead-letter-exchange"] = self.config.retry_exchange
        elif self.config.final_dlx_exchange:
            args["x-dead-letter-exchange"] = self.config.final_dlx_exchange

        if self.config.declare_exchange_for_bind:
            await self.channel.declare_exchange(
                self.config.exchange_name_for_bind, type=self.config.exchange_type_for_bind, durable=True
            )

        if self.config.declare_queue:
            q = await self.channel.declare_queue(
                self.config.queue_name,
                durable=self.config.durable_queue,
                exclusive=self.config.exclusive_queue,
                auto_delete=self.config.auto_delete_queue,
                arguments=args,
            )
            self.actual_queue_name = q.name

        if self.config.exchange_name_for_bind:
            queue_obj = await self.channel.get_queue(self.actual_queue_name)
            await queue_obj.bind(self.config.exchange_name_for_bind, routing_key=self.config.routing_key_for_bind)

        if self.config.final_dlx_exchange:
            await self.channel.declare_exchange(self.config.final_dlx_exchange, type=ExchangeType.DIRECT, durable=True)
            if self.config.final_dlq:
                final_q = await self.channel.declare_queue(self.config.final_dlq, durable=True)
                await final_q.bind(self.config.final_dlx_exchange, routing_key=self.config.final_dlq_routing_key)

            pub_config = PublisherConfig(
                exchange_name=self.config.final_dlx_exchange, declare_exchange_if_missing=False
            )
            self.final_dlx_publisher = await Publisher.create(pub_config, self.conn_manager)

        if self.config.enable_retry_mechanism:
            await self.channel.declare_exchange(self.config.retry_exchange, type=ExchangeType.FANOUT, durable=True)

            retry_q = await self.channel.declare_queue(
                self.config.retry_queue,
                durable=True,
                arguments={
                    "x-message-ttl": self.config.retry_ttl_ms,
                    "x-dead-letter-exchange": self.config.exchange_name_for_bind,
                },
            )
            await retry_q.bind(self.config.retry_exchange)

    async def start_consuming(self) -> None:
        logger = ctx.get_logger()

        if not self.channel:
            raise RuntimeError("Call setup() first")

        queue = await self.channel.get_queue(self.actual_queue_name)

        async def _on_message(message: AbstractIncomingMessage) -> None:
            await self._internal_queue.put(message)

        await queue.consume(_on_message, no_ack=False)
        logger.info(f"[*] Waiting for messages on {self.actual_queue_name} (Batch: {self.batch_size})")

        try:
            await self._batching_loop()
        except asyncio.CancelledError:
            logger.info("Graceful shutdown triggered. Processing remaining messages...")
            await self._process_leftovers()

    async def _batching_loop(self) -> None:
        logger = ctx.get_logger()
        batch: list[AbstractIncomingMessage] = []

        while True:
            try:
                timeout = self.batch_timeout_sec if batch else None
                msg = await asyncio.wait_for(self._internal_queue.get(), timeout=timeout)
                batch.append(msg)

                if len(batch) >= self.batch_size:
                    logger.debug(f"Batch size {len(batch)} reached. Processing...")
                    await self._process_batch(batch)
                    batch = []

            except asyncio.TimeoutError:
                if batch:
                    logger.debug(f"Timeout reached. Processing batch of {len(batch)} messages.")
                    await self._process_batch(batch)
                    batch = []

    async def _process_leftovers(self) -> None:
        batch: list[AbstractIncomingMessage] = []
        while not self._internal_queue.empty():
            batch.append(self._internal_queue.get_nowait())
            if len(batch) >= self.batch_size:
                await self._process_batch(batch)
                batch = []
        if batch:
            await self._process_batch(batch)

    async def _process_batch(self, batch: list[AbstractIncomingMessage]) -> None:
        logger = ctx.get_logger()
        if not batch:
            return

        failed_map = await self.handler(batch)

        if not failed_map:
            last_msg = batch[-1]
            await last_msg.ack(multiple=True)
            logger.info(f"Successfully Ack'd entire batch (size: {len(batch)})")
            return

        for msg in batch:
            tag = msg.delivery_tag
            if tag is None:
                continue

            err = failed_map.get(tag)
            if err:
                await self._handle_single_failed_message(msg, err)
            else:
                await msg.ack()

    async def _handle_single_failed_message(self, msg: AbstractIncomingMessage, err: Exception) -> None:
        logger = ctx.get_logger()

        if isinstance(err, FatalRabbitError):
            logger.error("Fatal error, routing to final DLX directly", exc_info=err)
            await self._publish_to_final_dlx(msg)
            return

        if isinstance(err, RequeueRabbitError):
            logger.info("Requeueing message due to graceful shutdown")
            await msg.nack(requeue=True)
            return

        if not self.config.enable_retry_mechanism:
            logger.info("Retry disabled. Nacking message to DLX.")
            await msg.nack(requeue=False)
            return

        death_count = self._get_death_count(msg)

        if death_count < self.config.max_retries:
            logger.info(f"Nacking message for retry (attempt {death_count + 1})")
            await msg.nack(requeue=False)
        else:
            logger.info("Max retries reached. Publishing to final DLX.")
            await self._publish_to_final_dlx(msg)

    def _get_death_count(self, msg: AbstractIncomingMessage) -> int:
        """
        Аналог Go-type assertions для безопасного парсинга хидеров RabbitMQ.
        Mypy требует проверять тип на каждом шаге.
        """
        headers = msg.headers
        if not isinstance(headers, dict):
            return 0

        x_death_list = headers.get("x-death", [])
        if not isinstance(x_death_list, list):
            return 0

        for death in x_death_list:
            if isinstance(death, dict):
                if death.get("queue") == self.actual_queue_name:
                    count = death.get("count", 0)
                    if isinstance(count, int):
                        return count
        return 0

    async def _publish_to_final_dlx(self, msg: AbstractIncomingMessage) -> None:
        logger = ctx.get_logger()

        if not self.final_dlx_publisher:
            await msg.nack(requeue=False)
            return

        try:
            # Pylance ругается на msg.headers, так как его тип - Union.
            # Мы создаем переменную с точно известным типом dict.
            headers_to_send: dict[str, Any] = {}

            # Проверяем реальный тип в рантайме.
            if isinstance(msg.headers, dict):
                # Внутри этого блока Pylance и Mypy знают, что msg.headers - это dict.
                headers_to_send = msg.headers

            await self.final_dlx_publisher.publish(
                routing_key=self.config.final_dlq_routing_key,
                body=msg.body,
                headers=headers_to_send,  # Теперь мы передаем переменную с гарантированным типом.
            )
            await msg.ack()
            logger.info("Successfully manually published to final DLX")
        except Exception as e:
            logger.error("Failed to publish to final DLX", exc_info=e)
            await msg.nack(requeue=False)

    async def close(self) -> None:
        if self.final_dlx_publisher:
            await self.final_dlx_publisher.close()
        if self.channel and not self.channel.is_closed:
            await self.channel.close()
