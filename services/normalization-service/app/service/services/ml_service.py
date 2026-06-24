import time
from typing import Sequence

from app.domain.entities import AdToNormalize
from app.pkg.context import ctx
from app.service.outgoing_ports.ml_ports import EmbeddingPort


class MLInferenceService:
    def __init__(self, embedder: EmbeddingPort):
        self.embedder = embedder

    async def process_batch(self, ads: Sequence[AdToNormalize]) -> None:
        logger = ctx.get_logger()

        ml_candidates = [ad for ad in ads if ad.is_eligible_for_ml]
        if not ml_candidates:
            return

        texts_to_process = [ad.semantic_text for ad in ml_candidates]
        logger.info("Launching ML Models", count=len(texts_to_process))

        start_time = time.perf_counter()
        embedding_results = await self.embedder.generate_embeddings(texts_to_process)
        duration = time.perf_counter() - start_time
        logger.info("ML inference completed", duration_sec=f"{duration:.4f}")

        for ad, vector in zip(ml_candidates, embedding_results, strict=True):
            ad.semantic_vector = vector

            logger.debug("ML Semantic Matching", ad_id=ad.ad_id)
