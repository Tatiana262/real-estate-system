from typing import cast

import torch
from sentence_transformers import SentenceTransformer


def load_e5_model(model_path: str) -> SentenceTransformer:
    torch.set_num_threads(2)

    device: str = "cuda" if torch.cuda.is_available() else "cpu"

    # Mypy считает, что type(raw_model) == Any
    raw_model = SentenceTransformer(model_path, device=device)

    # Жестко "приводим" тип для Mypy
    model = cast(SentenceTransformer, raw_model)
    return model
