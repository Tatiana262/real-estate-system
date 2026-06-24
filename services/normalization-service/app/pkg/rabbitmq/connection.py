import asyncio

from aio_pika import connect_robust
from aio_pika.abc import AbstractChannel, AbstractRobustConnection

from app.pkg.context import ctx

# logger = logging.getLogger("rabbitmq.connection")


class ConnectionManager:
    """Управляет единственным (Singleton) соединением с RabbitMQ"""

    _instance: "ConnectionManager | None" = None
    _lock = asyncio.Lock()

    def __init__(self, url: str) -> None:
        self.url = url
        self._connection: AbstractRobustConnection | None = None
        self._conn_lock = asyncio.Lock()

    @classmethod
    async def get_manager(cls, url: str) -> "ConnectionManager":
        async with cls._lock:
            if cls._instance is None:
                cls._instance = cls(url)
                await cls._instance.get_connection()
            return cls._instance

    async def get_connection(self) -> AbstractRobustConnection:
        logger = ctx.get_logger()

        async with self._conn_lock:
            if self._connection is None or self._connection.is_closed:
                logger.debug("ConnectionManager: Connecting...")
                self._connection = await connect_robust(self.url)
                logger.debug("ConnectionManager: Connected successfully!")

            # Для Mypy: гарантируем, что self._connection больше не None
            assert self._connection is not None
            return self._connection

    async def get_channel(self) -> AbstractChannel:
        conn = await self.get_connection()
        return await conn.channel()

    async def close(self) -> None:
        logger = ctx.get_logger()

        async with self._conn_lock:
            if self._connection and not self._connection.is_closed:
                logger.debug("ConnectionManager: Closing the connection...")
                await self._connection.close()
                logger.debug("ConnectionManager: Connection closed successfully.")
