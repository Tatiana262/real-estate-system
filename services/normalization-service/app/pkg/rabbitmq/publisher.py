import asyncio
from dataclasses import dataclass, field
from typing import Any

from aio_pika import DeliveryMode, ExchangeType, Message
from aio_pika.abc import AbstractChannel, AbstractExchange

from app.pkg.context import ctx

from .connection import ConnectionManager


@dataclass
class PublisherConfig:
    exchange_name: str
    exchange_type: str | ExchangeType = ExchangeType.DIRECT
    durable_exchange: bool = True
    auto_delete_exchange: bool = False
    internal_exchange: bool = False
    exchange_args: dict[str, Any] = field(default_factory=dict)
    declare_exchange_if_missing: bool = True


@dataclass
class MessagePayload:
    routing_key: str
    body: bytes
    headers: dict[str, Any] | None = None
    correlation_id: Any = None


class Publisher:
    def __init__(self, config: PublisherConfig, channel: AbstractChannel) -> None:
        self.config = config
        self.channel = channel
        self.exchange: AbstractExchange | None = None

    @classmethod
    async def create(cls, config: PublisherConfig, conn_manager: ConnectionManager) -> "Publisher":
        channel = await conn_manager.get_channel()
        publisher = cls(config, channel)
        await publisher._setup()
        return publisher

    async def _setup(self) -> None:
        logger = ctx.get_logger()

        if self.config.declare_exchange_if_missing:
            logger.debug(f"Declaring exchange: {self.config.exchange_name} ({self.config.exchange_type})")
            self.exchange = await self.channel.declare_exchange(
                name=self.config.exchange_name,
                type=self.config.exchange_type,
                durable=self.config.durable_exchange,
                auto_delete=self.config.auto_delete_exchange,
                internal=self.config.internal_exchange,
                arguments=self.config.exchange_args,
            )
        elif self.config.exchange_name:
            self.exchange = await self.channel.get_exchange(self.config.exchange_name)
        else:
            self.exchange = self.channel.default_exchange

    async def publish(self, routing_key: str, body: bytes, headers: dict[str, Any] | None = None) -> None:
        if not self.exchange:
            raise RuntimeError("Publisher not initialized")

        message = Message(body=body, headers=headers or {}, delivery_mode=DeliveryMode.PERSISTENT)

        await self.exchange.publish(message, routing_key=routing_key, mandatory=False)

    async def publish_batch(self, messages: list[MessagePayload]) -> list[Any]:
        logger = ctx.get_logger()

        if not messages:
            return []

        if not self.exchange:
            raise RuntimeError("Publisher not initialized")

        tasks = []
        for msg in messages:
            pika_msg = Message(body=msg.body, headers=msg.headers or {}, delivery_mode=DeliveryMode.PERSISTENT)
            # Создаем корутины на отправку
            task = self.exchange.publish(pika_msg, routing_key=msg.routing_key, mandatory=False)
            tasks.append(task)

        # Выполняем все корутины одновременно
        # return_exceptions=True перехватывает ошибки сети/брокера для каждого сообщения
        results = await asyncio.gather(*tasks, return_exceptions=True)

        failed_correlation_ids = []
        for msg_payload, result in zip(messages, results, strict=True):
            if isinstance(result, Exception):
                logger.error("Failed to publish message", correlation_id=msg_payload.correlation_id, exc_info=result)
                failed_correlation_ids.append(msg_payload.correlation_id)

        return failed_correlation_ids

    async def close(self) -> None:
        logger = ctx.get_logger()

        if self.channel and not self.channel.is_closed:
            await self.channel.close()
            logger.info("Publisher closed.")
