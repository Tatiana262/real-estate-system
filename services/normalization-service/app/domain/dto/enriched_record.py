from typing import Any

from pydantic import BaseModel


class EnrichedRecord(BaseModel):
    ad_id: str
    trace_id: str
    task_id: str
    semantic_vector: list[float] | None = None

    # Мы используем Any (или можете перечислить Union[PropertyApartmentDTO, ...])
    general_dto: Any | None = None
    category_dto: Any | None = None
