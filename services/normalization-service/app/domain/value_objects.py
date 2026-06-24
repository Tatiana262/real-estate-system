from enum import Enum

from .exceptions import InvalidSourceError


class SourceType(str, Enum):
    KUFAR = "kufar"
    REALT = "realt"

    @classmethod
    def create(cls, value: str) -> "SourceType":
        try:
            return cls(value.lower())
        except ValueError as err:
            raise InvalidSourceError(f"Unknown source: {value}") from err


# # Вариант 2: Класс (Идеально для сложной валидации, например, % уверенности)
# @dataclass(frozen=True)  # frozen=True делает объект неизменяемым (Read-Only)!
# class ConfidenceScore:
#     value: float

#     def __post_init__(self) -> None:
#         if not (0.0 <= self.value <= 1.0):
#             raise InvalidConfidenceScoreError(f"Confidence must be between 0 and 1; received: {self.value}")

#     def is_highly_confident(self, threshold: float = 0.9) -> bool:
#         return self.value >= threshold
