from typing import Any

import structlog


def bind_context(**kwargs: Any) -> None:
    """
    Кладет переменные в глобальный контекст текущей асинхронной задачи.
    Эти переменные будут автоматически добавлены во ВСЕ логи,
    вызванные через ctx.get_logger() в рамках этой задачи.
    """
    # Используем встроенный механизм structlog!
    structlog.contextvars.bind_contextvars(**kwargs)


def get_logger() -> Any:
    """
    Возвращает логгер, который уже привязан к процессору merge_contextvars
    и автоматически подтянет всё, что мы положили через bind_context().
    """
    return structlog.get_logger()


def clear_context() -> None:
    """
    ОЧЕНЬ ВАЖНАЯ ФУНКЦИЯ ДЛЯ КОНСЬЮМЕРОВ.
    Очищает контекст текущей задачи.
    """
    structlog.contextvars.clear_contextvars()
