from abc import ABC, abstractmethod


class EmbeddingPort(ABC):
    @abstractmethod
    async def generate_embeddings(self, texts: list[str]) -> list[list[float]]:
        """Генерирует эмбеддинги для батча текстов."""
        pass


class ClassifierPort(ABC):
    @abstractmethod
    def classify_batch(self, texts: list[str], candidate_labels: list[str]) -> list[tuple[str, float]]:
        """Возвращает список кортежей (label, confidence) для батча текстов."""
        pass
