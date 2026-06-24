from dataclasses import dataclass
from datetime import datetime

from .value_objects import SourceType


@dataclass
class AdToNormalize:
    """Сущность объявления, находящегося в процессе нормализации."""

    # Идентификация
    ad_id: str
    source: SourceType
    category: str
    parsed_at: datetime
    status: str
    semantic_text: str
    semantic_vector: list[float] | None = None

    @property
    def is_eligible_for_ml(self) -> bool:
        return bool(self.semantic_text)
