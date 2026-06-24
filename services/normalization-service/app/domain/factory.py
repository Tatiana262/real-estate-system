from datetime import datetime
from typing import Any

from .entities import AdToNormalize
from .value_objects import SourceType


class AdEntityFactory:
    """Фабрика (ACL), защищающая домен от внешнего мусора."""

    @classmethod
    def create_from_raw(
        cls, source_str: str, ad_id: str, category: str, parsed_at: datetime, raw_data: dict[str, Any], status: str
    ) -> AdToNormalize:

        # 1. Безопасно парсим источник в Value Object (тут может вылететь InvalidSourceError)
        source_vo = SourceType.create(source_str)

        title = (raw_data.get("title") or "").strip()
        headline = (raw_data.get("headline") or "").strip()
        body = (raw_data.get("description") or "").strip()
        semantic_text = ". ".join([p for p in [title, headline, body] if p])

        return AdToNormalize(
            ad_id=ad_id,
            source=source_vo,
            category=category,
            status=status,
            parsed_at=parsed_at,
            semantic_text=semantic_text,
        )
