import logging
import logging.config
import sys
from types import TracebackType

# python-json-logger не нужен, structlog справится сам
import structlog
from structlog.types import EventDict, WrappedLogger


def rename_event_key(logger: WrappedLogger, method_name: str, event_dict: EventDict) -> EventDict:
    """Переименовывает ключ 'event' в 'message' для совместимости с ELK."""
    if "event" in event_dict:
        event_dict["msg"] = event_dict.pop("event")
    return event_dict


def uppercase_and_map_level(logger: WrappedLogger, method_name: str, event_dict: EventDict) -> EventDict:
    """Переводит уровень лога в верхний регистр и заменяет WARNING на WARN."""
    if "level" in event_dict:
        level_str = str(event_dict["level"]).upper()

        # Меняем WARNING на WARN
        if level_str == "WARNING":
            level_str = "WARN"

        event_dict["level"] = level_str

    return event_dict


def setup_logging(log_level: str = "INFO", is_json: bool = True) -> None:
    """Настраивает structlog и стандартный logging для работы в связке."""

    # 1. Процессоры, которые будут выполняться для ВСЕХ логов
    shared_processors: list[structlog.types.Processor] = [
        structlog.contextvars.merge_contextvars,
        structlog.stdlib.add_logger_name,
        structlog.stdlib.add_log_level,
        uppercase_and_map_level,
        structlog.processors.TimeStamper(fmt="iso", key="time"),
        structlog.stdlib.PositionalArgumentsFormatter(),
        structlog.processors.StackInfoRenderer(),
        structlog.processors.format_exc_info,
        structlog.processors.UnicodeDecoder(),
        rename_event_key,
    ]

    # 2. Финальный процессор-рендерер, который превращает словарь в строку
    # Он будет разным для JSON и для консоли
    final_processor: structlog.types.Processor

    if is_json:
        final_processor = structlog.processors.JSONRenderer(ensure_ascii=False)

    else:
        final_processor = structlog.dev.ConsoleRenderer(colors=True)

    # 3. Собираем весь конвейер structlog
    structlog.configure(
        processors=[
            # Сначала стандартные процессоры
            *shared_processors,
            # Затем процессор, который отдает управление стандартному logging
            structlog.stdlib.ProcessorFormatter.wrap_for_formatter,
        ],
        logger_factory=structlog.stdlib.LoggerFactory(),
        wrapper_class=structlog.stdlib.BoundLogger,
        cache_logger_on_first_use=True,
    )

    # 4. Настраиваем стандартный logging, чтобы он использовал наш конвейер
    formatter = structlog.stdlib.ProcessorFormatter(
        # Этот процессор будет вызван structlog'ом для финального рендеринга
        processor=final_processor,
        # Этот базовый форматтер просто выводит уже готовую строку
        foreign_pre_chain=shared_processors,
    )

    handler = logging.StreamHandler(sys.stdout)
    handler.setFormatter(formatter)

    # Конфигурируем корневой логгер
    root_logger = logging.getLogger()
    root_logger.addHandler(handler)
    root_logger.setLevel(log_level.upper())

    # Заглушаем болтливые библиотеки, чтобы они не засоряли вывод
    # Мы не удаляем их обработчики, а просто повышаем им уровень логирования
    for lib_name in ["aiormq", "aio_pika", "asyncio", "PIL", "hpack", "httpx"]:
        logging.getLogger(lib_name).setLevel(logging.WARNING)

    # Добавляем в лог информацию о необработанных исключениях
    def handle_exception(
        exc_type: type[BaseException], exc_value: BaseException, exc_traceback: TracebackType | None
    ) -> None:
        if issubclass(exc_type, KeyboardInterrupt):
            sys.__excepthook__(exc_type, exc_value, exc_traceback)
            return

        logger = structlog.get_logger("uncaught_exception")
        logger.error("Uncaught exception", exc_info=(exc_type, exc_value, exc_traceback))

    sys.excepthook = handle_exception
