from datetime import datetime
from typing import Any

from pydantic import BaseModel, Field


# Pydantic автоматически распарсит JSON, проверит типы и
# конвертирует строки с датами в datetime, а UUID в объекты UUID!
class NormalizationTaskDTO(BaseModel):
    task_id: str
    strategy: str
    source: str
    source_ad_id: str
    parsed_at: datetime
    category: str
    status: str
    metadata: dict[str, Any] = Field(default_factory=dict)
    payload: dict[str, Any] = Field(default_factory=dict)
