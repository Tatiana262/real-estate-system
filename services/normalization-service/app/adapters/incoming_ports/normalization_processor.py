from dataclasses import dataclass, field
from datetime import datetime
from typing import Any, Protocol


@dataclass
class BatchItem:
    message_id: int
    task_id: str
    trace_id: str
    source: str
    ad_id: str
    category: str
    parsed_at: datetime
    status: str
    payload: dict[str, Any] = field(default_factory=dict)


@dataclass
class BatchResult:
    batch_error: Exception | None = None
    item_errors: dict[int, Exception] = None  # type: ignore


class NormalizationProcessor(Protocol):  # Аналог Go-интерфейса
    async def execute(self, items: list[BatchItem]) -> BatchResult: ...
