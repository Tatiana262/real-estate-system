import asyncio
from typing import Any

from app.service.outgoing_ports.ml_ports import EmbeddingPort


class E5EmbeddingAdapter(EmbeddingPort):
    def __init__(self, model: Any) -> None:
        self._model = model

    async def generate_embeddings(self, texts: list[str]) -> list[list[float]]:
        # Слой приложения вызывает этот метод через await.
        # Адаптер сам отправляет тяжелые вычисления в отдельный поток.
        return await asyncio.to_thread(self._generate_sync, texts)

    def _generate_sync(self, texts: list[str]) -> list[list[float]]:
        processed_texts = [t if t.startswith("passage: ") else f"passage: {t}" for t in texts]

        raw_embeddings = self._model.encode(
            processed_texts,
            convert_to_numpy=True,
            normalize_embeddings=True,
        )
        return raw_embeddings.tolist()  # type: ignore
