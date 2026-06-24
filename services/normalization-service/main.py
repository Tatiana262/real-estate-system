import asyncio
import os

from app.app import App
from app.config import load_config
from app.pkg.logger.logging_config import setup_logging

os.environ["OMP_NUM_THREADS"] = "2"
os.environ["MKL_NUM_THREADS"] = "2"


async def main() -> None:
    cfg = load_config()
    app = App(cfg)
    setup_logging(log_level=cfg.logger.level, is_json=cfg.logger.is_json)

    await app.setup()  # Подключаемся к RabbitMQ, грузим модели (блокирующий вызов)
    await app.run()  # Начинаем слушать очереди, ждем Ctrl+C


if __name__ == "__main__":
    asyncio.run(main())
